# schemainfer-go

Infer a JSON Schema draft from JSONL records. One JSON value per line in, one draft 2020-12 schema out.

## Quick start

go install github.com/sgrvng75/schemainfer-go@latest

schemainfer samples.jsonl --out schema.json

samples.jsonl:

{"id":1,"name":"alpha","tags":["db"]}
{"id":2,"name":"beta"}
{"id":3,"name":"gamma","tags":["cache","db"]}

schema.json:

{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {
    "id": { "type": "integer" },
    "name": { "type": "string" },
    "tags": { "type": "array", "items": { "type": "string" } }
  },
  "required": ["id","name"]
}

## How it works

- Reads each non-empty line with `json.Decoder` and `UseNumber`.
- Merges types across records; `integer` plus `number` becomes `number`.
- Object keys are required only when present in every sample at that level.
- Array item schemas are merged across all elements.
- Nested objects and arrays are inferred recursively.
- Output maps use Go's stable JSON key ordering, so diffs stay readable.

## Options

| flag | default | purpose |
| --- | --- | --- |
| `--out` | stdout | Output file path. |
| `--title` | none | Adds a schema `title`. |

Both `--out schema.json` and `--out=schema.json` work. Flags can follow the input path.

Exit codes:

- `0` schema written
- `1` read, parse, or write error

## Output format

The root schema always includes the draft 2020-12 `$schema` URL. The tool does not emit `$defs`, `oneOf`, `anyOf`, or enum guesses; it keeps the inferred shape small and predictable. Arrays with no elements stay `{"type":"array"}`.

## Development & Tests

Project layout:

- `main.go` parses flags, reads the file, and writes JSON.
- `infer.go` contains the merge and finalize logic.
- `infer_test.go` covers required fields, numeric merging, arrays, and CLI output.

Run the suite with:

gofmt -w .
go test ./...

The tests use only the Go standard library and temporary files.

## Limits & License

Large records are capped by the scanner buffer at 1 MiB per line. Inference is structural only; it does not validate values or resolve remote references. Licensed under MIT.
