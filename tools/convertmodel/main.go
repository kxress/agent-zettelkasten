// Command convertmodel downloads the pinned blink-8M revision, checks its
// files, and writes the int8 vectors and vocabulary that zettel builds in.
//
// Run from the repository root: go run ./tools/convertmodel
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	repo     = "minishlab/blink-8M"
	revision = "54c84674b9493639220a4762db2ce261a61daa4d"
	out      = "cmd/zettel/model"
)

var checksums = map[string]string{
	"config.json":       "daa72b103b89a3fe0a5620710f518b5723347301a0142eef7b0413600382fa9a",
	"tokenizer.json":    "37cd76732f3877bd1863b9dbc209984ebd70f8361e4e322f8d06426848e0ced1",
	"model.safetensors": "e10d60e7e4b2cbaafaf3282f1eec108b597047f8013088f77178aa2ef0055866",
}

const notice = `The embedding model in this folder is derived from blink-8M
(https://huggingface.co/minishlab/blink-8M, revision %s),
quantized to int8 by tools/convertmodel. It is distributed under the MIT
License:

MIT License

Copyright (c) 2024 Stephan Tulkens and Thomas van Dongen (MinishLab)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "convertmodel:", err)
		os.Exit(1)
	}
}

func fetch(name string) ([]byte, error) {
	resp, err := http.Get(fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s", repo, revision, name))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", name, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != checksums[name] {
		return nil, fmt.Errorf("%s: sha256 %s, want %s", name, got, checksums[name])
	}
	return data, nil
}

func run() error {
	files := map[string][]byte{}
	for name := range checksums {
		data, err := fetch(name)
		if err != nil {
			return err
		}
		files[name] = data
	}

	// The embedder in cmd/zettel/embed.go hard-codes this configuration.
	var cfg struct {
		HiddenDim int  `json:"hidden_dim"`
		Normalize bool `json:"normalize"`
	}
	if err := json.Unmarshal(files["config.json"], &cfg); err != nil {
		return err
	}
	var tok struct {
		Normalizer struct {
			Type         string `json:"type"`
			Lowercase    bool   `json:"lowercase"`
			StripAccents *bool  `json:"strip_accents"`
			CleanText    bool   `json:"clean_text"`
			Chinese      bool   `json:"handle_chinese_chars"`
		} `json:"normalizer"`
		PreTokenizer struct {
			Type string `json:"type"`
		} `json:"pre_tokenizer"`
		Model struct {
			Type     string         `json:"type"`
			Unk      string         `json:"unk_token"`
			Prefix   string         `json:"continuing_subword_prefix"`
			MaxChars int            `json:"max_input_chars_per_word"`
			Vocab    map[string]int `json:"vocab"`
		} `json:"model"`
	}
	if err := json.Unmarshal(files["tokenizer.json"], &tok); err != nil {
		return err
	}
	n, m := tok.Normalizer, tok.Model
	if !cfg.Normalize || cfg.HiddenDim != 256 || n.Type != "BertNormalizer" || !n.Lowercase || n.StripAccents != nil ||
		!n.CleanText || !n.Chinese || tok.PreTokenizer.Type != "BertPreTokenizer" || m.Type != "WordPiece" ||
		m.Unk != "[UNK]" || m.Vocab["[UNK]"] != 0 || m.Prefix != "##" || m.MaxChars != 100 {
		return errors.New("the model's configuration differs from what embed.go implements")
	}
	vocab := make([]string, len(m.Vocab))
	for token, id := range m.Vocab {
		if id < 0 || id >= len(vocab) || vocab[id] != "" || strings.Contains(token, "\n") {
			return fmt.Errorf("vocabulary entry %q %d", token, id)
		}
		vocab[id] = token
	}

	st := files["model.safetensors"]
	size := binary.LittleEndian.Uint64(st[:8])
	var header map[string]json.RawMessage
	if err := json.Unmarshal(st[8:8+size], &header); err != nil {
		return err
	}
	var tensor struct {
		Dtype   string `json:"dtype"`
		Shape   []int  `json:"shape"`
		Offsets []int  `json:"data_offsets"`
	}
	if len(header) > 2 {
		return fmt.Errorf("%d tensors, want only embeddings", len(header))
	}
	if err := json.Unmarshal(header["embeddings"], &tensor); err != nil {
		return err
	}
	if tensor.Dtype != "F32" || len(tensor.Shape) != 2 || tensor.Shape[0] != len(vocab) || tensor.Shape[1] != cfg.HiddenDim {
		return fmt.Errorf("embeddings tensor %s %v", tensor.Dtype, tensor.Shape)
	}
	raw := st[8+size:][tensor.Offsets[0]:tensor.Offsets[1]]
	rows, dim := tensor.Shape[0], tensor.Shape[1]

	// Format: "ZMV1", rows and dim as uint32, a float32 scale per row, then
	// the int8 rows. A value is its int8 times its row's scale.
	var vec []byte
	vec = append(vec, "ZMV1"...)
	vec = binary.LittleEndian.AppendUint32(vec, uint32(rows))
	vec = binary.LittleEndian.AppendUint32(vec, uint32(dim))
	quant := make([]byte, 0, rows*dim)
	for r := range rows {
		row := make([]float32, dim)
		var maxAbs float64
		for i := range row {
			row[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[(r*dim+i)*4:]))
			maxAbs = math.Max(maxAbs, math.Abs(float64(row[i])))
		}
		scale := float32(maxAbs / 127)
		vec = binary.LittleEndian.AppendUint32(vec, math.Float32bits(scale))
		for _, x := range row {
			q := 0.0
			if scale > 0 {
				q = math.Round(float64(x / scale))
			}
			quant = append(quant, byte(int8(q)))
		}
	}
	vec = append(vec, quant...)

	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for name, data := range map[string][]byte{
		"blink-8M.vec":   vec,
		"blink-8M.vocab": []byte(strings.Join(vocab, "\n")),
		"LICENSE":        []byte(fmt.Sprintf(notice, revision)),
	} {
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("wrote %s: %d tokens x %d, %d bytes\n", out, rows, dim, len(vec))
	return nil
}
