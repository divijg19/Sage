// Package frontmatter parses and updates the optional YAML header used by
// Sage entry and template files.
package frontmatter

import (
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

const delimiter = "---"

// Meta is the subset of front matter Sage understands.
type Meta struct {
	Title         string `yaml:"title"`
	Kind          string `yaml:"kind"`
	SuggestedKind string `yaml:"suggested_kind"`
}

// Split separates front matter from the body. header excludes the delimiters.
// ok is false when raw does not start with a front matter block.
func Split(raw string) (header []string, body string, ok bool) {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")

	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	if start >= len(lines) || strings.TrimSpace(lines[start]) != delimiter {
		return nil, raw, false
	}
	for i := start + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == delimiter {
			return lines[start+1 : i], strings.Join(lines[i+1:], "\n"), true
		}
	}
	return nil, raw, false
}

// Parse extracts known metadata fields. Malformed YAML is treated as absent
// metadata; the body is still returned so callers keep the user's content.
func Parse(raw string) (Meta, string, bool) {
	header, body, ok := Split(raw)
	if !ok {
		return Meta{}, raw, false
	}

	var meta Meta
	_ = yaml.Unmarshal([]byte(strings.Join(header, "\n")), &meta)
	return meta, body, true
}

// Set returns raw with title and kind set in its front matter, adding a front
// matter block when one is missing. Other keys are preserved.
func Set(raw, title, kind string) string {
	header, body, ok := Split(raw)
	if !ok {
		body = strings.TrimSpace(raw)
	}

	hasTitle, hasKind := false, false
	for i, line := range header {
		key, _, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		switch strings.TrimSpace(key) {
		case "title":
			header[i] = "title: " + Scalar(title)
			hasTitle = true
		case "kind":
			if kind != "" {
				header[i] = "kind: " + Scalar(kind)
			}
			hasKind = true
		}
	}

	var insert []string
	if !hasTitle {
		insert = append(insert, "title: "+Scalar(title))
	}
	if !hasKind && kind != "" {
		insert = append(insert, "kind: "+Scalar(kind))
	}
	header = append(insert, header...)

	body = strings.TrimSpace(body)
	out := "---\n" + strings.Join(header, "\n") + "\n---\n"
	if body != "" {
		out += "\n" + body + "\n"
	}
	return out
}

// Scalar renders a string as a single YAML scalar.
func Scalar(s string) string {
	b, err := yaml.Marshal(s)
	if err != nil {
		return strconv.Quote(s)
	}
	out := strings.TrimSuffix(string(b), "\n")
	if !strings.Contains(out, "\n") {
		return out
	}

	// Multi-line strings would produce a block scalar; force an escaped,
	// single-line double-quoted scalar instead.
	node := &yaml.Node{Kind: yaml.ScalarNode, Value: s, Style: yaml.DoubleQuotedStyle}
	if b, err := yaml.Marshal(node); err == nil {
		return strings.TrimSuffix(string(b), "\n")
	}
	return out
}
