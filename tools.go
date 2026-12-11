package main

import (
	"encoding/json"
	"errors"
)

var errUnknownTool = errors.New("unknown tool")

var optProps = map[string]any{
	"separator":     map[string]any{"type": "string", "description": "Separator, default -."},
	"maxLength":     map[string]any{"type": "integer", "description": "Max length, word-boundary trimmed. 0 means no limit."},
	"dropStopwords": map[string]any{"type": "boolean", "description": "Drop a small English stopword list."},
	"stopwords":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Exact stopwords to drop instead of the default list."},
	"keepCase":      map[string]any{"type": "boolean", "description": "Do not lowercase."},
}

func schema(extra map[string]any, required []string) map[string]any {
	props := map[string]any{}
	for k, v := range optProps {
		props[k] = v
	}
	for k, v := range extra {
		props[k] = v
	}
	return map[string]any{"type": "object", "properties": props, "required": required}
}

var toolDefs = []map[string]any{
	{"name": "slug_make", "description": "Convert one title to a URL slug with Latin transliteration.",
		"inputSchema": schema(map[string]any{"text": map[string]any{"type": "string", "description": "Title to slugify."}}, []string{"text"})},
	{"name": "slug_batch", "description": "Convert a list of titles to slugs, optionally making them unique with numeric suffixes.",
		"inputSchema": schema(map[string]any{
			"titles": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Titles, order preserved."},
			"unique": map[string]any{"type": "boolean", "description": "Suffix duplicates and name empty slugs untitled."},
		}, []string{"titles"})},
}

func callTool(name string, raw json.RawMessage) (string, error) {
	var args struct {
		Text          string   `json:"text"`
		Titles        []string `json:"titles"`
		Unique        bool     `json:"unique"`
		Separator     string   `json:"separator"`
		MaxLength     int      `json:"maxLength"`
		DropStopwords bool     `json:"dropStopwords"`
		Stopwords     []string `json:"stopwords"`
		KeepCase      bool     `json:"keepCase"`
	}
	_ = json.Unmarshal(raw, &args)
	opts := Options{Separator: args.Separator, MaxLength: args.MaxLength,
		DropStopwords: args.DropStopwords, Stopwords: args.Stopwords, KeepCase: args.KeepCase}
	switch name {
	case "slug_make":
		s, err := Slug(args.Text, opts)
		if err != nil {
			return "", err
		}
		b, _ := json.Marshal(map[string]any{"slug": s})
		return string(b), nil
	case "slug_batch":
		out, err := SlugBatch(args.Titles, opts, args.Unique)
		if err != nil {
			return "", err
		}
		b, _ := json.Marshal(map[string]any{"slugs": out})
		return string(b), nil
	}
	return "", errUnknownTool
}
