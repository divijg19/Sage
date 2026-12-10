package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/divijg19/sage/internal/template"
)

func selectTemplateInteractively(templates []template.Template) *template.Template {
	if len(templates) == 0 {
		return nil
	}
	if !stdinIsTTY() {
		fmt.Fprintln(os.Stderr, "No template selected: stdin is not a terminal.")
		return nil
	}

	fmt.Println("Choose template:")
	fmt.Println("  0) empty")
	for i, t := range templates {
		fmt.Printf("  %d) %s\n", i+1, t.Name)
	}

	choice, err := strconv.Atoi(strings.TrimSpace(prompt("> ")))
	if err != nil || choice <= 0 || choice > len(templates) {
		return nil
	}
	return &templates[choice-1]
}
