# vstore-cli

A file-backed vector store for small dense embeddings. Vectors live in a single
JSON document; similarity is plain cosine distance computed in memory. The tool
is meant for evaluation runs where a few thousand vectors need to be inspected
by hand rather than served at scale.

## Quick start

    go build -o vstore .
    ./vstore put -db store.json -id doc-1 -vec doc-1.json
    ./vstore query -db store.json -vec doc-1.json -k 3

## Commands and flags

| Command | Flags | Purpose |
| --- | --- | --- |
| put | -db, -id, -vec, -dim | insert or replace one vector |
| get | -db, -id | print one vector as JSON |
| del | -db, -id | remove one vector |
| query | -db, -vec, -k | top-k cosine matches |
| list | -db | sorted ids and count |
| fetch | -db, -url, -dim | pull a JSON batch over HTTP |

`-db` defaults to `store.json`. `-dim` only applies when the file does not yet
exist; later writes must match the stored dimension. `-k` defaults to 5 and is
clamped to the number of stored vectors. The `fetch` endpoint must return
`{"dim": N, "vectors": [{"id": ..., "vec": [...]}]}`.

Vector files may be a bare array or an object with a `vec` field:

    [0.12, -0.44, 0.90, 0.01]

## Sample output

    $ ./vstore query -db store.json -vec doc-1.json -k 2
    [
      {
        "id": "doc-7",
        "score": 0.9812
      },
      {
        "id": "doc-3",
        "score": 0.774
      }
    ]

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | success |
| 1 | runtime error: missing file, bad JSON, dimension mismatch |
| 2 | unknown command or bad usage |

## Tests

    go test ./...
