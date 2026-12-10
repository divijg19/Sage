package template

import (
	"strings"

	"github.com/divijg19/sage/internal/frontmatter"
)

func parseTemplate(filename, raw string) Template {
	name := strings.TrimSuffix(filename, ".md")

	meta, body, ok := frontmatter.Parse(raw)
	if !ok {
		return Template{Name: name, Body: raw}
	}

	return Template{
		Name:          name,
		SuggestedKind: strings.TrimSpace(meta.SuggestedKind),
		Body:          strings.TrimSpace(body),
	}
}
