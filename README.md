# tabknit

**Lossless tabular JSON-to-LLM token compressor — cuts API/tool JSON array token overhead by 45%–67% with automatic round-trip JSON equality verification.**

Zero dependencies. Single Go binary. Compresses repetitive JSON arrays of objects (GitHub issues, database rows, Stripe invoices, Kubernetes pods) into clean schema-once tabular notation (`issues[25]{id,state,title}:`) that LLMs parse effortlessly and `tabknit unpack` restores back to exact JSON bit-for-bit.

## Why tabknit?

Every tool call returning a JSON array repeats the exact same field names (`"assignee":`, `"priority":`, `"updated_at":`) hundreds of times in your context window:

| Format (25 GitHub Issues) | Bytes | Est. Tokens | Savings vs Pretty | Lossless Round-Trip |
|---|---|---|---|---|
| Pretty JSON | 6,925 | 1,732 | 0.0% | Yes |
| Minified JSON | 4,434 | 1,109 | 36.0% | Yes |
| **`tabknit` Packed** | **2,307** | **577** | **66.7% (48.0% vs minified)** | **Verified (`reflect.DeepEqual`)** |

## Features

- **100% Lossless Type Preservation**: Distinguishes numbers (`42`) vs numeric strings (`"42"`), booleans (`true`) vs `"true"`, `null` vs `"null"`, empty strings `""`, missing sparse keys (`~`), commas/quotes/newlines, and embedded JSON arrays/objects.
- **Built-In Round-Trip Verification**: Every `tabknit pack` automatically decodes its own output and verifies structural equality against the original JSON before returning.
- **Instant Token & Dollar Benchmark (`tabknit bench`)**: Compares Pretty JSON, Minified JSON, and `tabknit` packed format with estimated cost savings per 10,000 LLM calls.
- **Unix Pipe Ready**: Works on files or stdin/stdout (`cat tool_output.json | tabknit pack -`).
- **Zero External Dependencies**: Pure Go 1.22+ standard library.

## Quick Start

```bash
go install github.com/zhaizhoux/tabknit/cmd/tabknit@latest

# 1) Try the 100% offline 25-issue benchmark & compression demo
tabknit demo

# 2) Compress any JSON API/tool response for LLM prompts
tabknit pack issues.json --out issues.tab
cat issues.json | tabknit pack -

# 3) Losslessly decode back to JSON
tabknit unpack issues.tab --pretty --out restored.json

# 4) Benchmark token savings on your own JSON payload
tabknit bench issues.json --format table
```

## Real Demo Output (`tabknit demo`)

```text
tabknit — Lossless Tabular JSON-to-LLM Token Compressor
============================================================
Input             : demo/github-issues-25.json
Round-Trip Check  : VERIFIED=true (100% lossless JSON equality)

  Format          Bytes     Est. Tokens   Savings vs Pretty
  ---------------------------------------------------------
  Pretty JSON     6925      1732          0.0%
  Minified JSON   4434      1109          36.0%
  tabknit Packed  2307      577           66.7% (48.0% vs minified)

Estimated Input Cost Saved : $13.30 per 10,000 calls (vs minified @ $2.50/1M tok)

Sample Packed Output (first 8 lines):
------------------------------------------------------------
issues[25]{assignee,comments,id,labels,priority,state,title,updated_at}:
bob,1,1001,["bug","backend"],medium,open,Fix latency spike in worker pool #1,2026-12-02
carol,2,1002,["bug","backend"],low,open,Fix latency spike in worker pool #2,2026-12-03
dave,3,1003,["bug","backend"],high,open,Fix latency spike in worker pool #3,2026-12-04
alice,4,1004,["bug","backend"],medium,closed,Fix latency spike in worker pool #4,2026-12-05
null,5,1005,["bug","backend"],low,open,Fix latency spike in worker pool #5,2026-12-06
carol,6,1006,["bug","backend"],high,open,Fix latency spike in worker pool #6,2026-12-07
dave,7,1007,["bug","backend"],medium,open,"Retry backoff, queue #7",2026-12-08
... (28 total lines)
```

## Architecture

- `internal/tab/tab.go`: Schema-once tabular encoder, quote/bracket-aware lossless cell parser, automatic round-trip verifier, and benchmark engine.
- `internal/tab/render.go`: Table and JSON benchmark formatters.
- `cmd/tabknit/main.go`: CLI entry point (`pack`, `unpack`, `bench`, `demo`, `version`).

## Development

```bash
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```

## License

MIT — see [LICENSE](LICENSE).
