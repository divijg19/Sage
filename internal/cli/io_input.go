package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
)

var stdinReader = bufio.NewReader(os.Stdin)

// stdinIsTTY reports whether stdin is an interactive terminal. Prompts use it
// so piped or CI invocations never block waiting for input. Note that a plain
// character-device check is not enough: /dev/null is a character device too.
func stdinIsTTY() bool {
	return term.IsTerminal(os.Stdin.Fd())
}

// prompt displays a label and reads a single line of input.
func prompt(label string) string {
	if !stdinIsTTY() {
		return ""
	}
	fmt.Print(label)
	input, _ := stdinReader.ReadString('\n')
	return strings.TrimSpace(input)
}

// confirm asks the user a yes/no question.
// Default is NO unless the user explicitly answers yes.
func confirm(label string) bool {
	if !stdinIsTTY() {
		return false
	}
	fmt.Print(label)
	input, _ := stdinReader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	return input == "y" || input == "yes"
}

// confirmDefaultYes asks the user a yes/no question.
// Default is YES unless the user explicitly answers no.
func confirmDefaultYes(label string) bool {
	if !stdinIsTTY() {
		return true
	}
	fmt.Print(label)
	input, _ := stdinReader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	return input != "n" && input != "no"
}
