// slugpress: URL slug generator.
//
// Usage:
//
//	slugpress slug [flags] <title>...
//	slugpress batch [flags] [--unique]     one title per stdin line
//	slugpress mcp
//
// Flags: --sep -  --max N  --stopwords  --stopword-list a,the  --keep-case
// Local and deterministic: the transliteration table is in the binary.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "slugpress:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("no command given")
	}
	switch args[0] {
	case "slug":
		opts, rest, _, err := parseFlags(args[1:])
		if err != nil {
			return err
		}
		if len(rest) == 0 {
			return fmt.Errorf("slug needs a title")
		}
		s, err := Slug(strings.Join(rest, " "), opts)
		if err != nil {
			return err
		}
		fmt.Println(s)
		return nil
	case "batch":
		opts, rest, unique, err := parseFlags(args[1:])
		if err != nil {
			return err
		}
		var titles []string
		if len(rest) > 0 {
			titles = rest
		} else {
			sc := bufio.NewScanner(os.Stdin)
			sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
			for sc.Scan() {
				titles = append(titles, sc.Text())
			}
			if err := sc.Err(); err != nil {
				return err
			}
		}
		out, err := SlugBatch(titles, opts, unique)
		if err != nil {
			return err
		}
		for _, s := range out {
			fmt.Println(s)
		}
		return nil
	case "mcp":
		return serveMCP()
	case "-h", "--help", "help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `slugpress - URL slug generator

Commands:
  slug [flags] <title>...    Print one slug.
  batch [flags] [--unique]   One title per stdin line (or per argument),
                             one slug per line out. --unique suffixes
                             duplicates with -2, -3, and so on.
  mcp                        Serve slug_make and slug_batch over MCP stdio.

Flags:
  --sep -             Separator (default "-"; no letters, digits, spaces).
  --max N             Max length, trimmed at a word boundary.
  --stopwords         Drop a small English stopword list.
  --stopword-list a,the
                      Drop exactly these words instead.
  --keep-case         Do not lowercase.

Latin diacritics and ligatures transliterate (cafe, strasse, aesop);
& + @ % and friends become words; unknown scripts are dropped.
`)
}

func parseFlags(args []string) (Options, []string, bool, error) {
	fs := flag.NewFlagSet("slugpress", flag.ContinueOnError)
	sep := fs.String("sep", "-", "separator")
	max := fs.Int("max", 0, "max length")
	stop := fs.Bool("stopwords", false, "drop default stopwords")
	list := fs.String("stopword-list", "", "comma separated stopwords")
	keep := fs.Bool("keep-case", false, "keep case")
	unique := fs.Bool("unique", false, "dedupe batch output")
	if err := fs.Parse(args); err != nil {
		return Options{}, nil, false, err
	}
	opts := Options{Separator: *sep, MaxLength: *max, DropStopwords: *stop, KeepCase: *keep}
	if *list != "" {
		opts.Stopwords = strings.Split(*list, ",")
	}
	return opts, fs.Args(), *unique, nil
}
