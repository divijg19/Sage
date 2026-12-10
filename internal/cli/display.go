package cli

import "strings"

// displayTitle returns a printable title with a stable fallback.
func displayTitle(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "(untitled)"
	}
	return title
}
