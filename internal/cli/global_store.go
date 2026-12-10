package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/divijg19/sage/internal/store"
)

func globalDBPath() string {
	dir := sageDir()
	if dir == "" {
		return ""
	}

	// Reasoning logs are private: keep the directory and database readable
	// only by the user. SQLite's WAL/SHM files inherit the database mode.
	_ = os.MkdirAll(dir, 0o700)
	_ = os.Chmod(dir, 0o700)

	path := filepath.Join(dir, "sage.db")
	if f, err := os.OpenFile(path, os.O_CREATE, 0o600); err == nil {
		_ = f.Close()
	}
	_ = os.Chmod(path, 0o600)
	return path
}

func openGlobalStore() (*store.Store, error) {
	path := globalDBPath()
	if path == "" {
		return nil, fmt.Errorf("could not determine Sage directory")
	}
	return store.Open(path)
}
