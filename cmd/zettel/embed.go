package main

import (
	_ "embed"
	"encoding/binary"
	"math"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The model is blink-8M, converted by tools/convertmodel; see model/LICENSE.
const modelName = "blink-8M@54c84674b949"

var (
	//go:embed model/blink-8M.vec
	modelVectors []byte
	//go:embed model/blink-8M.vocab
	modelVocab string
)

const (
	embedDim       = 256
	maxTokens      = 512 // as Model2Vec truncates by default here
	maxWordChars   = 100
	unknownToken   = 0
	subwordPrefix  = "##"
	vectorByteSize = embedDim // a stored vector is int8
)

// embedder is a Model2Vec static model: a text's vector is the mean of its
// WordPiece tokens' vectors, normalized.
type embedder struct {
	vocab  map[string]int
	scales []float32
	rows   []int8
}

// loadModel parses the built-in model once per process.
var loadModel = sync.OnceValue(parseModel)

func parseModel() *embedder {
	rows := int(binary.LittleEndian.Uint32(modelVectors[4:]))
	dim := int(binary.LittleEndian.Uint32(modelVectors[8:]))
	if string(modelVectors[:4]) != "ZMV1" || dim != embedDim {
		panic("zettel: the built-in model is malformed")
	}
	e := &embedder{vocab: make(map[string]int, rows), scales: make([]float32, rows)}
	for i := range rows {
		e.scales[i] = math.Float32frombits(binary.LittleEndian.Uint32(modelVectors[12+4*i:]))
	}
	data := modelVectors[12+4*rows:]
	e.rows = make([]int8, len(data))
	for i, b := range data {
		e.rows[i] = int8(b)
	}
	for i, token := range strings.Split(strings.ReplaceAll(modelVocab, "\r\n", "\n"), "\n") {
		e.vocab[token] = i
	}
	return e
}

// normalizeText does what Hugging Face's BertNormalizer does with
// clean_text, handle_chinese_chars and lowercase set, and strip_accents
// unset, which then follows lowercase.
func normalizeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == 0 || r == 0xfffd || (unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r'):
		case unicode.IsSpace(r):
			b.WriteByte(' ')
		case isChineseChar(r):
			b.WriteByte(' ')
			b.WriteRune(r)
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	var o strings.Builder
	for _, r := range norm.NFD.String(b.String()) {
		if !unicode.Is(unicode.Mn, r) {
			o.WriteRune(r)
		}
	}
	return strings.ToLower(o.String())
}

// isChineseChar covers the CJK blocks BERT splits per character.
func isChineseChar(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) || (r >= 0x20000 && r <= 0x2A6DF) ||
		(r >= 0x2A700 && r <= 0x2B73F) || (r >= 0x2B740 && r <= 0x2B81F) || (r >= 0x2B820 && r <= 0x2CEAF) ||
		(r >= 0xF900 && r <= 0xFAFF) || (r >= 0x2F800 && r <= 0x2FA1F)
}

func isBertPunct(r rune) bool {
	return (r >= 33 && r <= 47) || (r >= 58 && r <= 64) || (r >= 91 && r <= 96) || (r >= 123 && r <= 126) || unicode.IsPunct(r)
}

// pretokenize splits at whitespace and around each punctuation character.
func pretokenize(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		start := 0
		for i, r := range w {
			if isBertPunct(r) {
				if start < i {
					out = append(out, w[start:i])
				}
				out = append(out, string(r))
				start = i + len(string(r))
			}
		}
		if start < len(w) {
			out = append(out, w[start:])
		}
	}
	return out
}

// tokenize is greedy longest-match WordPiece, without special tokens.
func (e *embedder) tokenize(text string) []int {
	var ids []int
	for _, w := range pretokenize(normalizeText(text)) {
		if len(ids) >= maxTokens {
			break
		}
		if len([]rune(w)) > maxWordChars {
			ids = append(ids, unknownToken)
			continue
		}
		var pieces []int
		for start := 0; start < len(w); {
			found := -1
			end := len(w)
			for ; end > start; end-- {
				sub := w[start:end]
				if start > 0 {
					sub = subwordPrefix + sub
				}
				if id, ok := e.vocab[sub]; ok {
					found = id
					break
				}
			}
			if found < 0 {
				pieces = []int{unknownToken}
				break
			}
			pieces = append(pieces, found)
			start = end
		}
		ids = append(ids, pieces...)
	}
	if len(ids) > maxTokens {
		ids = ids[:maxTokens]
	}
	return ids
}

// embed returns a text's normalized vector; nil when it has no known token.
func (e *embedder) embed(text string) []float32 {
	v := make([]float32, embedDim)
	n := 0
	for _, id := range e.tokenize(text) {
		if id == unknownToken { // Model2Vec drops unknown tokens
			continue
		}
		scale := e.scales[id]
		for i, q := range e.rows[id*embedDim : (id+1)*embedDim] {
			v[i] += float32(q) * scale
		}
		n++
	}
	if n == 0 {
		return nil
	}
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return nil
	}
	k := float32(1 / math.Sqrt(sum))
	for i := range v {
		v[i] *= k
	}
	return v
}

// packVector stores a unit vector as int8, 256 bytes.
func packVector(v []float32) []byte {
	if v == nil {
		return nil
	}
	out := make([]byte, vectorByteSize)
	for i, x := range v {
		out[i] = byte(int8(math.Round(float64(max(-1, min(1, x)) * 127))))
	}
	return out
}

// cosine of a unit query vector and a packed vector.
func cosine(q []float32, packed []byte) float32 {
	var s float32
	for i, b := range packed {
		s += q[i] * float32(int8(b))
	}
	return s / 127
}
