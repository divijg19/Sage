package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceFile_OverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")

	if err := os.WriteFile(src, []byte("new"), 0o600); err != nil {
		t.Fatalf("write src: %v", err)
	}
	if err := os.WriteFile(dst, []byte("old"), 0o600); err != nil {
		t.Fatalf("write dst: %v", err)
	}

	if err := replaceFile(src, dst); err != nil {
		t.Fatalf("replaceFile: %v", err)
	}

	b, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if string(b) != "new" {
		t.Fatalf("expected dst to be replaced, got %q", b)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("expected src to be gone, err=%v", err)
	}
}

func TestUniquePath_NeverReusesExisting(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "backup")

	if got := uniquePath(base); got != base {
		t.Fatalf("expected free path %q, got %q", base, got)
	}
	if err := os.WriteFile(base, nil, 0o600); err != nil {
		t.Fatalf("write base: %v", err)
	}
	if got := uniquePath(base); got != base+".1" {
		t.Fatalf("expected %q.1, got %q", base, got)
	}
	if err := os.WriteFile(base+".1", nil, 0o600); err != nil {
		t.Fatalf("write .1: %v", err)
	}
	if got := uniquePath(base); got != base+".2" {
		t.Fatalf("expected %q.2, got %q", base, got)
	}
}
