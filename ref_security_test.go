package ref

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/sha1"
)

func TestStoreRejectsSymlinkedReferenceDirectory(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".vstodo")
	if err := os.MkdirAll(filepath.Join(gitDir, "refs"), 0o755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(gitDir, "refs", "heads")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	store := NewStore(gitDir)
	if err := store.WriteRef("refs/heads/main", sha1.Digest{1}); err == nil {
		t.Fatal("WriteRef accepted a symlinked reference directory")
	}
	if _, err := os.Lstat(filepath.Join(outside, "main")); !os.IsNotExist(err) {
		t.Fatalf("reference write escaped into symlink target: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(outside, "main.lock")); !os.IsNotExist(err) {
		t.Fatalf("reference lock escaped into symlink target: %v", err)
	}
}
