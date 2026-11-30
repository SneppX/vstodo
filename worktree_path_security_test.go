package main

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/app"
	"vstodo/internal/repo"
)

func TestWorktreePathRejectsSymlinkedParent(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	a := &app.App{Repo: &repo.Repository{Root: root}}
	if _, err := worktreePath(a, "linked/secret.txt"); err == nil {
		t.Fatal("worktreePath accepted a symlinked parent directory")
	}
}
