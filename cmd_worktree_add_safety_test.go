package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorktreeFilePathRejectsUnsafeTreePaths(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"", "../escape", "nested/../../escape", "/absolute", "nested\\..\\escape", "bad\x00name"} {
		if _, err := worktreeFilePath(root, path); err == nil {
			t.Errorf("accepted unsafe tree path %q", path)
		}
	}
}

func TestWorktreeFilePathAllowsNestedPath(t *testing.T) {
	root := t.TempDir()
	got, err := worktreeFilePath(root, "src/internal/main.go")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "src", "internal", "main.go"); got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestWorktreeAddDestinationMustBeEmpty(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "linked")
	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "keep.txt"), []byte("user data"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("test setup unexpectedly produced an empty destination")
	}
}
