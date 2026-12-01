package ref

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/sha1"
)

func TestDeletePackedOnlyRefDoesNotLeaveEmptyDirectories(t *testing.T) {
	gitDir := t.TempDir()
	packed := sha1.Digest{42}
	if err := os.WriteFile(filepath.Join(gitDir, "packed-refs"), []byte(
		packed.Hex()+" refs/heads/feature/deep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := NewStore(gitDir)
	if err := store.DeleteRef("refs/heads/feature/deep"); err != nil {
		t.Fatalf("DeleteRef: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gitDir, "refs", "heads")); !os.IsNotExist(err) {
		t.Fatalf("packed-only deletion left generated namespace directories: %v", err)
	}
	if info, err := os.Stat(filepath.Join(gitDir, "refs")); err != nil || !info.IsDir() {
		t.Fatalf("packed-only deletion removed or damaged refs root: %v", err)
	}
}
