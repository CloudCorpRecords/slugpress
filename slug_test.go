package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSlugBasics(t *testing.T) {
	cases := map[string]string{
		"Hello World":              "hello-world",
		"  Leading and trailing  ": "leading-and-trailing",
		"Multiple---dashes___here": "multiple-dashes-here",
		"Don't Panic!":             "dont-panic",
		"It’s a test":              "its-a-test",
		"Top 10 Tips for 2026":     "top-10-tips-for-2026",
		"C++ and C#":               "c-plus-plus-and-c",
		"Fish & Chips":             "fish-and-chips",
		"Email me @ home":          "email-me-at-home",
		"100% Coverage":            "100-percent-coverage",
		"$5 or €4 or £3":           "dollar-5-or-euro-4-or-pound-3",
		"a/b\\c:d;e,f.g?h=i":       "a-b-c-d-e-f-g-h-i",
		"":                         "",
		"!!! ???":                  "",
		"snake_case_name":          "snake-case-name",
		"CamelCase Stays One Word": "camelcase-stays-one-word",
		"Version 1.2.3 Released":   "version-1-2-3-released",
		"“Quoted” — dashed…":       "quoted-dashed",
		"Tabs\tand\nnewlines":      "tabs-and-newlines",
		"90° in the Shade":         "90-degrees-in-the-shade",
		"3 × 4 = 12":               "3-x-4-12",
		"½ a Dozen":                "1-2-a-dozen",
		"Trademark™ Thing®":        "trademark-thing",
		"emoji 🎉 party":            "emoji-party",
		"日本語 Title Here":           "title-here",
	}
	for in, want := range cases {
		got, err := Slug(in, Options{})
		if err != nil || got != want {
			t.Errorf("Slug(%q)=%q,%v want %q", in, got, err, want)
		}
	}
}

func TestTransliteration(t *testing.T) {
	cases := map[string]string{
		"Café Über Alles":      "cafe-uber-alles",
		"Straße":               "strasse",
		"STRASSE ẞ":            "strasse-ss",
		"Æsop's Fables":        "aesops-fables",
		"Œuvre d'art":          "oeuvre-dart",
		"naïve façade":         "naive-facade",
		"Señor Niño":           "senor-nino",
		"Łódź, Polska":         "lodz-polska",
		"İstanbul":             "istanbul",
		"Þór and Ðáð":          "thor-and-dad",
		"Smörgåsbord":          "smorgasbord",
		"Crème brûlée":         "creme-brulee",
		"Dvořák":               "dvorak",
		"Việt Nam":             "viet-nam",
		"Zürich":               "zurich",
		"København":            "kobenhavn",
		"Björk Guðmundsdóttir": "bjork-gudmundsdottir",
		"François Mitterrand":  "francois-mitterrand",
		"Škoda Žilina":         "skoda-zilina",
		"cafe\u0301 combining": "cafe-combining", // e + combining acute
	}
	for in, want := range cases {
		got, _ := Slug(in, Options{})
		if got != want {
			t.Errorf("Slug(%q)=%q want %q", in, got, want)
		}
	}
}

func TestOptions(t *testing.T) {
	if s, _ := Slug("Hello World", Options{Separator: "_"}); s != "hello_world" {
		t.Errorf("sep: %q", s)
	}
	if s, _ := Slug("Hello World", Options{Separator: "."}); s != "hello.world" {
		t.Errorf("sep dot: %q", s)
	}
	if s, _ := Slug("Hello World", Options{KeepCase: true}); s != "Hello-World" {
		t.Errorf("case: %q", s)
	}
	if s, _ := Slug("The Quick and the Dead", Options{DropStopwords: true}); s != "quick-dead" {
		t.Errorf("stopwords: %q", s)
	}
	if s, _ := Slug("The And Of", Options{DropStopwords: true}); s != "the-and-of" {
		t.Errorf("stopwords must not empty a slug: %q", s)
	}
	if s, _ := Slug("Cats and Dogs", Options{Stopwords: []string{"dogs"}}); s != "cats-and" {
		t.Errorf("custom stopwords: %q", s)
	}
	for _, sep := range []string{"x", "1", " ", "----"} {
		if _, err := Slug("a b", Options{Separator: sep}); err == nil {
			t.Errorf("separator %q should fail", sep)
		}
	}
	if _, err := Slug("a", Options{MaxLength: -1}); err == nil {
		t.Error("negative max should fail")
	}
}

func TestMaxLength(t *testing.T) {
	title := "The quick brown fox jumps over"
	cases := map[int]string{
		100: "the-quick-brown-fox-jumps-over",
		30:  "the-quick-brown-fox-jumps-over",
		29:  "the-quick-brown-fox-jumps",
		15:  "the-quick-brown",
		14:  "the-quick",
		3:   "the",
		2:   "th", // first word alone too long: hard cut
		1:   "t",
	}
	for max, want := range cases {
		got, _ := Slug(title, Options{MaxLength: max})
		if got != want {
			t.Errorf("max %d = %q want %q", max, got, want)
		}
		if len(got) > max || strings.HasSuffix(got, "-") {
			t.Errorf("max %d produced %q", max, got)
		}
	}
}

func TestBatch(t *testing.T) {
	titles := []string{"Hello World", "Hello, World!", "hello world", "Hello World 2", "!!!", "???"}
	plain, err := SlugBatch(titles, Options{}, false)
	if err != nil || !reflect.DeepEqual(plain, []string{"hello-world", "hello-world", "hello-world", "hello-world-2", "", ""}) {
		t.Errorf("plain = %v, %v", plain, err)
	}
	uniq, _ := SlugBatch(titles, Options{}, true)
	want := []string{"hello-world", "hello-world-2", "hello-world-3", "hello-world-2-2", "untitled", "untitled-2"}
	if !reflect.DeepEqual(uniq, want) {
		t.Errorf("unique = %v want %v", uniq, want)
	}
	// A pre-existing -2 must be skipped, not collided with.
	got, _ := SlugBatch([]string{"Post 2", "Post", "Post"}, Options{}, true)
	if !reflect.DeepEqual(got, []string{"post-2", "post", "post-3"}) {
		t.Errorf("collision skip = %v", got)
	}
	if out, _ := SlugBatch(nil, Options{}, true); len(out) != 0 {
		t.Errorf("empty batch = %v", out)
	}
	if _, err := SlugBatch([]string{"x"}, Options{Separator: "x"}, false); err == nil {
		t.Error("bad options should fail the batch")
	}
}
