package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

const defaultDim = 8

const usageText = `vstore - file-backed vector store with cosine search

commands:
  put    -db FILE -id ID -vec FILE [-dim N]
  get    -db FILE -id ID
  del    -db FILE -id ID
  query  -db FILE -vec FILE [-k N]
  list   -db FILE
  fetch  -db FILE -url URL [-dim N]
`

var commands = map[string]bool{
	"put": true, "get": true, "del": true,
	"query": true, "list": true, "fetch": true,
}

func main() {
	if len(os.Args) < 2 || !commands[os.Args[1]] {
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	fs.SetOutput(os.Stderr)
	db := fs.String("db", "store.json", "store file")
	id := fs.String("id", "", "vector id")
	vecPath := fs.String("vec", "", "json file with a float array")
	url := fs.String("url", "", "http endpoint returning a vector batch")
	k := fs.Int("k", 5, "number of matches")
	dim := fs.Int("dim", defaultDim, "dimension for a new store")
	if err := fs.Parse(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(2)
	}
	if err := run(cmd, *db, *id, *vecPath, *url, *k, *dim); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(1)
	}
}

func run(cmd, db, id, vecPath, url string, k, dim int) error {
	s, err := openStore(db, dim)
	if err != nil {
		return err
	}
	switch cmd {
	case "put":
		vec, err := readVector(vecPath)
		if err != nil {
			return err
		}
		if err := s.Put(id, vec); err != nil {
			return err
		}
		return s.Save(db)
	case "get":
		vec, ok := s.Get(id)
		if !ok {
			return fmt.Errorf("id %q not found", id)
		}
		return printJSON(vec)
	case "del":
		if !s.Delete(id) {
			return fmt.Errorf("id %q not found", id)
		}
		return s.Save(db)
	case "query":
		vec, err := readVector(vecPath)
		if err != nil {
			return err
		}
		matches, err := s.Search(vec, k)
		if err != nil {
			return err
		}
		return printJSON(matches)
	case "list":
		return printJSON(listing{Count: s.Len(), IDs: s.IDs()})
	case "fetch":
		return fetchInto(s, db, url)
	}
	return fmt.Errorf("unknown command %q", cmd)
}

// listing is the payload printed by the list command.
type listing struct {
	Count int      `json:"count"`
	IDs   []string `json:"ids"`
}

func openStore(path string, dim int) (*Store, error) {
	if _, err := os.Stat(path); err == nil {
		s := NewStore(dim)
		if err := s.Load(path); err != nil {
			return nil, err
		}
		return s, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return NewStore(dim), nil
}

func readVector(path string) ([]float64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var arr []float64
	if err := json.Unmarshal(raw, &arr); err == nil && arr != nil {
		return arr, nil
	}
	var v Vector
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(v.Data) == 0 {
		return nil, fmt.Errorf("parse %s: no vector data", path)
	}
	return v.Data, nil
}

func printJSON(v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(raw))
	return err
}
