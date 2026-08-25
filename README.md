# tokcount

A Go utility for estimating token volume in a file tree. It uses a byte-class
heuristic rather than a model vocabulary, so counts are stable and useful for
relative sizing, not billing.

Source: https://github.com/oren238/tokcount

## Behaviour

- Recursively walks files and directories, reading regular files in full.
- Classifies bytes as word, whitespace, punctuation, or other.
- Word runs cost ceil(bytes / 4); whitespace runs cost one token.
- Punctuation costs one token per byte; other runs cost ceil(bytes / 2).
- `--json` emits sorted per-file counts plus a total.

## Usage

```sh
go run . corpus/ --json
```

Sample JSON lists files sorted by path and closes with a total object containing
files, bytes, and tokens.

Without `--json`, the command prints a fixed-width table.

## Edge cases and limits

- Empty files contribute zero bytes and zero tokens.
- Binary files are counted as bytes; there is no MIME detection.
- Read errors abort the run with a non-zero exit status.
- Large files are read one at a time to keep memory bounded by file size.
- The heuristic does not match BPE vocabularies or billing counters.

## Tests

```sh
go test ./...
```
