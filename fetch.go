package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxFetchBytes = 1 << 20

// remotePayload is the JSON shape accepted by the fetch command.
type remotePayload struct {
	Dim     int      `json:"dim"`
	Vectors []Vector `json:"vectors"`
}

// FetchVectors downloads a vector batch from an HTTP endpoint.
func FetchVectors(client *http.Client, url string) ([]Vector, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes))
	if err != nil {
		return nil, err
	}
	var payload remotePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	return payload.Vectors, nil
}

// fetchInto merges a remote batch into the store and persists the result.
func fetchInto(s *Store, db, url string) error {
	if url == "" {
		return errors.New("fetch requires -url")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	vectors, err := FetchVectors(client, url)
	if err != nil {
		return err
	}
	if len(vectors) == 0 {
		return errors.New("endpoint returned no vectors")
	}
	for _, v := range vectors {
		if err := s.Put(v.ID, v.Data); err != nil {
			return fmt.Errorf("vector %q: %w", v.ID, err)
		}
	}
	return s.Save(db)
}
