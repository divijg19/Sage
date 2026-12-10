package cli

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

// replaceFile replaces dst with src. On Windows os.Rename refuses to replace
// an existing file, so fall back to removing the destination and retrying.
func replaceFile(src, dst string) error {
	err := os.Rename(src, dst)
	if err == nil || runtime.GOOS != "windows" {
		return err
	}
	if rmErr := os.Remove(dst); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
		return err
	}
	return os.Rename(src, dst)
}

// uniquePath returns candidate if it does not exist yet, otherwise the first
// free "candidate.N" name. It never overwrites an existing file.
func uniquePath(candidate string) string {
	if _, err := os.Lstat(candidate); err != nil {
		return candidate
	}
	for i := 1; i < 10_000; i++ {
		next := fmt.Sprintf("%s.%d", candidate, i)
		if _, err := os.Lstat(next); err != nil {
			return next
		}
	}
	return candidate + "." + strconv.FormatInt(time.Now().UnixNano(), 10)
}
