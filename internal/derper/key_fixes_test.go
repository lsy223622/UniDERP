package derper

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureKeyRejectsSymlinkWithoutInfiniteRecursion(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "missing.key")
	link := filepath.Join(dir, "derper.key")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := EnsureKey(link); err == nil {
		t.Fatal("expected EnsureKey to reject dangling symlink")
	}
}
