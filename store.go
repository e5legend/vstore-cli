package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
)

// ErrDimMismatch is returned when a vector length differs from the store dimension.
var ErrDimMismatch = errors.New("vector dimension mismatch")

// Vector is one named embedding entry as written to disk.
type Vector struct {
	ID   string    `json:"id"`
	Data []float64 `json:"vec"`
}

// Match is a single cosine search hit.
type Match struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

// Store keeps dense float vectors in memory and persists them as one JSON file.
type Store struct {
	dim   int
	items map[string][]float64
}

// NewStore returns an empty store with a fixed dimension.
func NewStore(dim int) *Store {
	return &Store{dim: dim, items: make(map[string][]float64)}
}

// Dim reports the configured vector dimension.
func (s *Store) Dim() int { return s.dim }

// Len reports the number of stored vectors.
func (s *Store) Len() int { return len(s.items) }

// Put inserts or replaces a vector, rejecting mismatched dimensions.
func (s *Store) Put(id string, vec []float64) error {
	if id == "" {
		return errors.New("id must not be empty")
	}
	if len(vec) != s.dim {
		return fmt.Errorf("%w: got %d, want %d", ErrDimMismatch, len(vec), s.dim)
	}
	cp := make([]float64, len(vec))
	copy(cp, vec)
	s.items[id] = cp
	return nil
}

// Get returns a copy of the stored vector.
func (s *Store) Get(id string) ([]float64, bool) {
	vec, ok := s.items[id]
	if !ok {
		return nil, false
	}
	cp := make([]float64, len(vec))
	copy(cp, vec)
	return cp, true
}

// Delete removes a vector and reports whether it existed.
func (s *Store) Delete(id string) bool {
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}

// IDs returns the stored identifiers in sorted order.
func (s *Store) IDs() []string {
	ids := make([]string, 0, len(s.items))
	for id := range s.items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Cosine returns the cosine similarity of two equal-length vectors.
// A zero-norm operand yields 0 instead of a division by zero.
func Cosine(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("%w: %d vs %d", ErrDimMismatch, len(a), len(b))
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0, nil
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb)), nil
}

// Search ranks stored vectors by cosine similarity to q and returns the top k.
func (s *Store) Search(q []float64, k int) ([]Match, error) {
	if len(q) != s.dim {
		return nil, fmt.Errorf("%w: got %d, want %d", ErrDimMismatch, len(q), s.dim)
	}
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	matches := make([]Match, 0, len(s.items))
	for id, vec := range s.items {
		score, err := Cosine(q, vec)
		if err != nil {
			return nil, err
		}
		matches = append(matches, Match{ID: id, Score: score})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > k {
		matches = matches[:k]
	}
	return matches, nil
}

type storeFile struct {
	Dim     int      `json:"dim"`
	Vectors []Vector `json:"vectors"`
}

// Save writes the whole store to path as indented JSON.
func (s *Store) Save(path string) error {
	out := storeFile{Dim: s.dim, Vectors: make([]Vector, 0, len(s.items))}
	for _, id := range s.IDs() {
		out.Vectors = append(out.Vectors, Vector{ID: id, Data: s.items[id]})
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

// Load replaces the store contents with a file written by Save.
func (s *Store) Load(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var in storeFile
	if err := json.Unmarshal(raw, &in); err != nil {
		return err
	}
	if in.Dim <= 0 {
		return fmt.Errorf("invalid dimension %d", in.Dim)
	}
	s.dim = in.Dim
	s.items = make(map[string][]float64, len(in.Vectors))
	for _, v := range in.Vectors {
		if err := s.Put(v.ID, v.Data); err != nil {
			return err
		}
	}
	return nil
}
