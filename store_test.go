package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestCosineBasics(t *testing.T) {
	score, err := Cosine([]float64{1, 0}, []float64{1, 0})
	if err != nil || score != 1 {
		t.Fatalf("identical vectors: score=%v err=%v", score, err)
	}
	score, err = Cosine([]float64{1, 0}, []float64{0, 1})
	if err != nil || score != 0 {
		t.Fatalf("orthogonal vectors: score=%v err=%v", score, err)
	}
	if _, err := Cosine([]float64{1}, []float64{1, 2}); err == nil {
		t.Fatal("expected dimension error")
	}
}

func TestSearchOrder(t *testing.T) {
	s := NewStore(2)
	for id, vec := range map[string][]float64{
		"a": {1, 0},
		"b": {0.9, 0.1},
		"c": {0, 1},
	} {
		if err := s.Put(id, vec); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}
	matches, err := s.Search([]float64{1, 0}, 2)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(matches) != 2 || matches[0].ID != "a" || matches[1].ID != "b" {
		t.Fatalf("unexpected ranking: %+v", matches)
	}
	if _, err := s.Search([]float64{1, 0, 0}, 2); err == nil {
		t.Fatal("expected dimension error on query")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	s := NewStore(3)
	if err := s.Put("x", []float64{0.2, 0.4, 0.6}); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := s.Save(path); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded := NewStore(1)
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Dim() != 3 || loaded.Len() != 1 {
		t.Fatalf("unexpected store: dim=%d len=%d", loaded.Dim(), loaded.Len())
	}
	vec, ok := loaded.Get("x")
	if !ok || len(vec) != 3 || vec[2] != 0.6 {
		t.Fatalf("unexpected vector: %v ok=%v", vec, ok)
	}
}

func TestFetchVectorsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/vectors" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(remotePayload{
			Dim:     2,
			Vectors: []Vector{{ID: "n1", Data: []float64{0.5, 0.5}}},
		})
	}))
	defer srv.Close()
	vectors, err := FetchVectors(srv.Client(), srv.URL+"/vectors")
	if err != nil || len(vectors) != 1 || vectors[0].ID != "n1" {
		t.Fatalf("fetch: %v %+v", err, vectors)
	}
	if _, err := FetchVectors(srv.Client(), srv.URL+"/missing"); err == nil {
		t.Fatal("expected error for missing endpoint")
	}
}
