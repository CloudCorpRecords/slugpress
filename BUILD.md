# BUILD - slugpress (Go)

Date: 2026-12-10. Lane C of the dependencies resume (Rene directives
2026-12-06, resumed 2026-12-10). Catalog spec: go-shell catalog,
slugpress. Layout modeled on the proven cronnext staged tool.

## What it does

URL slug generator. Documented Latin transliteration table (Latin-1, common Latin Extended-A, Vietnamese, combining marks), symbols to words, configurable separator, word-boundary max length, default or exact stopwords, keep-case, and batch mode with collision-safe unique suffixes.

Fleet shape: one binary, CLI + MCP stdio server over the same logic
(tools: slug_make, slug_batch). Go standard library only, zero external module
dependencies, no network access, deterministic explicit inputs.

## Gates (run 2026-12-10, clean go1.23.4 at ~/workspace/tools/go-clean)

```
$ gofmt -l .        (no output)
$ go vet ./...      (clean)
$ go test ./... -v -count=1
PASS
ok  github.com/CloudCorpRecords/slugpress
```

5 test functions, all passing (about 80 asserted cases): basics, 19 transliterations, options and errors, 8 length limits, batch plain/unique/collision-skip.

CLI and MCP smoke (verified live, initialize + tools/list + tools/call
+ unknown-tool error over stdio): Cafe Uber Alles & More (accented) -> cafe-uber-alles-and-more; batch --unique -> hello-world, hello-world-2, untitled; MCP slug_batch Strasse variants -> strasse, strasse-2.

Dedupe before build: name absent from mcp-rebuild-100/NAMES.json and
from the hold list; GitHub repo existence checked through the API at
publish time and recorded in the lane ledger.

## Files

- go.mod - module github.com/CloudCorpRecords/slugpress, go 1.23
- slug.go - core logic
- main.go - CLI
- tools.go - MCP tool definitions and dispatch
- mcp.go - MCP stdio transport (JSON-RPC 2.0, stdlib only)
- slug_test.go - unit tests
- README.md, LICENSE (MIT), server.json (io.github.CloudCorpRecords/slugpress)
- BUILD.md - this record
