// Slug generation with a documented Latin transliteration table.
package main

import (
	"fmt"
	"strings"
	"unicode"
)

const serverName = "slugpress"

// Options controls Slug. Zero values give the defaults: "-" separator,
// no length limit, stopwords kept, lowercase.
type Options struct {
	Separator     string
	MaxLength     int
	DropStopwords bool
	Stopwords     []string // extra or replacement list when non-empty
	KeepCase      bool
}

// DefaultStopwords is a small English list used only when asked. It is
// deliberately short: aggressive lists mangle titles like "The Who".
var DefaultStopwords = []string{
	"a", "an", "and", "are", "as", "at", "be", "by", "for", "from", "in",
	"into", "is", "it", "of", "on", "or", "the", "to", "with",
}

// translit maps common Latin letters with diacritics and ligatures to ASCII.
// Coverage: Latin-1 Supplement, the common part of Latin Extended-A, plus
// a few symbols people actually put in titles. Anything else non-ASCII is
// dropped (and acts as a word boundary only if it is punctuation or space;
// unknown letters are dropped in place so "naïve" style words stay whole
// when the letter is known, and CJK titles slug to their ASCII parts).
var translit = map[rune]string{}

func init() {
	groups := map[string]string{
		"a":  "àáâãäåāăąǎȁȃạảấầẩẫậắằẳẵặ",
		"ae": "æǽ",
		"b":  "ḃḅ",
		"c":  "çćĉċč",
		"d":  "ďđðḋḍ",
		"e":  "èéêëēĕėęěȅȇẹẻẽếềểễệ",
		"g":  "ĝğġģ",
		"h":  "ĥħḥ",
		"i":  "ìíîïĩīĭįıǐȉȋịỉ",
		"ij": "ĳ",
		"j":  "ĵ",
		"k":  "ķĸ",
		"l":  "ĺļľŀłḷ",
		"m":  "ṃ",
		"n":  "ñńņňŉŋṇ",
		"o":  "òóôõöøōŏőǒȍȏọỏốồổỗộớờởỡợơ",
		"oe": "œ",
		"r":  "ŕŗřṛ",
		"s":  "śŝşšșṣ",
		"ss": "ß",
		"t":  "ţťŧțṭ",
		"th": "þ",
		"u":  "ùúûüũūŭůűųǔȕȗụủứừửữựư",
		"w":  "ŵ",
		"y":  "ýÿŷỳỵỷỹ",
		"z":  "źżž",
	}
	for ascii, runes := range groups {
		for _, r := range runes {
			translit[r] = ascii
			translit[unicode.ToUpper(r)] = ascii
		}
	}
	// Cases the generic upper-casing above does not round-trip, plus symbols.
	for r, s := range map[rune]string{
		'İ': "i", 'ẞ': "ss", 'Æ': "ae", 'Œ': "oe", 'Ð': "d", 'Þ': "th",
		'Ø': "o", 'Ł': "l", 'Đ': "d", 'Ħ': "h", 'Ŧ': "t", 'Ŋ': "n",
		'&': " and ", '+': " plus ", '@': " at ", '%': " percent ",
		'$': " dollar ", '€': " euro ", '£': " pound ", '©': " copyright ",
		'®': "", '™': "", '°': " degrees ", '×': " x ", '÷': " ",
		'¼': " 1-4 ", '½': " 1-2 ", '¾': " 3-4 ",
		'‘': "'", '’': "'", '“': "\"", '”': "\"", '–': "-", '—': "-",
		'‑': "-", '…': " ", '·': " ", '•': " ",
	} {
		translit[r] = s
	}
}

// words splits text into slug words: transliterated, apostrophes removed
// in place (don't becomes dont, not don-t), every other non-alphanumeric
// run is a boundary.
func words(text string, keepCase bool) []string {
	var b strings.Builder
	for _, r := range text {
		if s, ok := translit[r]; ok {
			b.WriteString(s)
			continue
		}
		switch {
		case r < 128:
			b.WriteRune(r)
		case unicode.Is(unicode.Mn, r): // combining mark: base letter already kept
		case unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r):
			b.WriteByte(' ')
		default:
			// Unknown script letter: dropped. Documented in the README.
		}
	}
	s := b.String()
	s = strings.ReplaceAll(s, "'", "")
	if !keepCase {
		s = strings.ToLower(s)
	}
	return strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	})
}

// Slug converts a title to a URL slug.
//
// Length trimming respects word boundaries: words are dropped from the end
// until the slug fits. If even the first word is too long it is hard-cut,
// because an empty slug is worse than a cut word. Stopword removal never
// empties a slug either: a title made only of stopwords keeps them.
func Slug(text string, opts Options) (string, error) {
	sep := opts.Separator
	if sep == "" {
		sep = "-"
	}
	if len(sep) > 3 {
		return "", fmt.Errorf("separator %q is too long (max 3 characters)", sep)
	}
	for _, r := range sep {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return "", fmt.Errorf("separator %q must not contain letters, digits, or spaces", sep)
		}
	}
	if opts.MaxLength < 0 {
		return "", fmt.Errorf("max length must not be negative")
	}
	ws := words(text, opts.KeepCase)
	if opts.DropStopwords || len(opts.Stopwords) > 0 {
		list := opts.Stopwords
		if len(list) == 0 {
			list = DefaultStopwords
		}
		stop := map[string]bool{}
		for _, w := range list {
			stop[strings.ToLower(strings.TrimSpace(w))] = true
		}
		var kept []string
		for _, w := range ws {
			if !stop[strings.ToLower(w)] {
				kept = append(kept, w)
			}
		}
		if len(kept) > 0 {
			ws = kept
		}
	}
	if len(ws) == 0 {
		return "", nil
	}
	slug := strings.Join(ws, sep)
	if opts.MaxLength > 0 && len(slug) > opts.MaxLength {
		for len(ws) > 1 && len(strings.Join(ws, sep)) > opts.MaxLength {
			ws = ws[:len(ws)-1]
		}
		slug = strings.Join(ws, sep)
		if len(slug) > opts.MaxLength {
			slug = slug[:opts.MaxLength]
			slug = strings.TrimRight(slug, sep)
		}
	}
	return slug, nil
}

// SlugBatch slugs each title, preserving order and count. With unique set,
// later duplicates gain -2, -3, ... suffixes (using the separator), and a
// suffix never collides with a slug that already ends in that number.
// Empty slugs become "untitled" in unique mode so every row stays usable.
func SlugBatch(titles []string, opts Options, unique bool) ([]string, error) {
	out := make([]string, len(titles))
	used := map[string]bool{}
	sep := opts.Separator
	if sep == "" {
		sep = "-"
	}
	for i, title := range titles {
		s, err := Slug(title, opts)
		if err != nil {
			return nil, err
		}
		if unique {
			if s == "" {
				s = "untitled"
			}
			base := s
			for n := 2; used[s]; n++ {
				s = fmt.Sprintf("%s%s%d", base, sep, n)
			}
			used[s] = true
		}
		out[i] = s
	}
	return out, nil
}
