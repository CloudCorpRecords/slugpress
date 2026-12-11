# slugpress

A URL slug generator with a real transliteration table: Latin diacritics
and ligatures become ASCII, symbols become words, length limits trim at
word boundaries, stopwords can drop, and batch mode can make a whole
list unique. Pure local computation, Go standard library only, no
network access and no external dependencies.

Part of the CloudCorpRecords fleet: one binary that works as a CLI and
as an MCP server over the same logic.

## Install

```
go install github.com/CloudCorpRecords/slugpress@v0.1.0
```

## CLI

```
slugpress slug "Cafe Uber Alles & More!"      # with accents in the title:
slugpress slug "Café Über Alles & More!"      # cafe-uber-alles-and-more
slugpress slug "Straße, Łódź, İstanbul"       # strasse-lodz-istanbul
slugpress slug --stopwords --max 15 "The Quick Brown Fox Jumps"
# quick-brown-fox
slugpress slug --sep _ --keep-case "Hello World"   # Hello_World

printf 'Hello World\nHello, World!\n!!!\n' | slugpress batch --unique
# hello-world
# hello-world-2
# untitled
```

## Rules, stated plainly

- Transliteration covers Latin-1 and the common part of Latin
  Extended-A, including ß to ss, æ to ae, œ to oe, þ to th, ø, ł, đ,
  Vietnamese tone letters, and combining marks (an e plus a combining
  acute slugs like a precomposed é).
- `& + @ % $ € £ © ° ×` and fractions become words (and, plus, at,
  percent, dollar, euro, pound, copyright, degrees, x, 1-2). Trademark
  and registered signs drop.
- Apostrophes vanish in place: "don't" is `dont`, never `don-t`.
- Letters from scripts with no table entry (CJK, Cyrillic, Greek, and
  so on) are dropped, so a mixed title slugs to its Latin parts. That
  is a documented limit, not a guess at romanization.
- `--max` drops whole words from the end; it hard-cuts only when the
  first word alone is too long, because an empty slug is worse.
- Stopword removal never empties a slug. The default list is small on
  purpose; `--stopword-list a,the` replaces it exactly.
- Batch `--unique` suffixes duplicates with -2, -3, and so on, skipping
  numbers that other slugs already own, and names empty slugs
  `untitled` so every row stays usable.

## MCP

`slugpress mcp` serves `slug_make` and `slug_batch` over stdio, with
the same options as the flags.

## Build and test

```
go build ./...
go test ./...
```

## License

MIT
