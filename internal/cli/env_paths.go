package cli

import (
	"os"
	"path/filepath"
	"strings"
)

// sageDir returns the Sage data directory. SAGE_DIR overrides the default
// ~/.sage location (useful for tests and isolated setups).
func sageDir() string {
	if dir := strings.TrimSpace(os.Getenv("SAGE_DIR")); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".sage")
}

func templateDir() string {
	dir := filepath.Join(sageDir(), "templates")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}
