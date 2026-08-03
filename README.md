# ctxpack-cli

Packs retrieved snippets into one token-bounded context block. Every text file
under the directory is ranked by term hits per token and filled greedily until
the budget runs out.

## Quick start

```
go build -o ctxpack .
./ctxpack snippets/ --budget 2048 --terms "cron,retry"
```

## Sample output

```
<!-- context block: 1874/2048 tokens, 6 snippets -->

## cron/retry.md (212 tokens)

retry the job after backoff
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--budget` | `2048` | token ceiling for the packed block |
| `--format` | `markdown` | `markdown` block or `plain` transcript |
| `--terms` | empty | comma separated ranking terms; empty scores every snippet 1 |
| `--stats` | `false` | selection summary on stderr |
| `--version` | `false` | print version and exit |

## Token estimate

`tokens = len(trimmed text) / 4`, with a floor of one for any non-empty file.
It is a heuristic: long identifiers and code read heavier than prose.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | block written |
| `1` | load or pack failure |
| `2` | bad flags or missing directory argument |

## Tests

```
go test ./...
go vet ./...
```
