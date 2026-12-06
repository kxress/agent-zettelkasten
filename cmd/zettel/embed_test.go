package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// goldenTolerance is how far below 1 the cosine between the CLI's vector
// and Model2Vec's float32 vector may fall; int8 storage costs about 1e-4.
const goldenTolerance = 0.001

func TestEmbedMatchesModel2Vec(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "golden-embeddings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden []struct {
		Text   string    `json:"text"`
		Vector []float32 `json:"vector"`
	}
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	e := loadModel()
	for _, g := range golden {
		got := e.embed(g.Text)
		var norm float64
		for _, x := range g.Vector {
			norm += float64(x) * float64(x)
		}
		if norm == 0 {
			if got != nil {
				t.Errorf("%.40q: want no vector", g.Text)
			}
			continue
		}
		if got == nil {
			t.Errorf("%.40q: no vector", g.Text)
			continue
		}
		var dot float64
		for i := range got {
			dot += float64(got[i]) * float64(g.Vector[i])
		}
		cos := dot / math.Sqrt(norm)
		if cos < 1-goldenTolerance {
			t.Errorf("%.40q: cosine %.5f", g.Text, cos)
		}
		if packed := cosine(got, packVector(got)); math.Abs(float64(packed)-1) > 0.01 {
			t.Errorf("%.40q: packed self-cosine %.4f", g.Text, packed)
		}
	}
}
