package template

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadAll(dir string) ([]Template, error) {
	var templates []Template

	// os.ReadDir returns entries sorted by filename, which defines the
	// user-facing numeric template IDs.
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil // no templates directory is fine
		}
		return nil, fmt.Errorf("read templates %s: %w", dir, err)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(e.Name(), ".md") {
			continue
		}

		path := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		t := parseTemplate(e.Name(), string(b))
		templates = append(templates, t)
	}

	return templates, nil
}
