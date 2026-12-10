package cli

import "strings"

// splitCommandLine splits an editor command into argv the way a POSIX shell
// would for simple cases: whitespace separates words, single quotes are
// literal, double quotes allow backslash escapes, and backslash escapes the
// next character outside single quotes.
func splitCommandLine(s string) []string {
	var args []string
	var current strings.Builder
	var quote rune
	escaped := false
	started := false

	flush := func() {
		if started {
			args = append(args, current.String())
			current.Reset()
			started = false
		}
	}

	for _, r := range s {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
			started = true
		case r == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			started = true
		case r == '\'' || r == '"':
			quote = r
			started = true
		case r == ' ' || r == '\t' || r == '\n':
			flush()
		default:
			current.WriteRune(r)
			started = true
		}
	}
	flush()

	return args
}
