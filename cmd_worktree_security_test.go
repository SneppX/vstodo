package main

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/app"
	"vstodo/internal/repo"
)

func TestResolveManagedWorktreePathRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	a := &app.App{Repo: &repo.Repository{Root: root}}
	for _, candidate := range []string{"..", "../outside", "nested/../../outside", "."} {
		if _, err := resolveManagedWorktreePath(a, candidate); err == nil {
			t.Errorf("accepted unsafe worktree path %q", candidate)
		}
	}
}

func TestResolveManagedWorktreePathRejectsAbsolutePath(t *testing.T) {
	root := t.TempDir()
	a := &app.App{Repo: &repo.Repository{Root: root}}
	if _, err := resolveManagedWorktreePath(a, filepath.Join(t.TempDir(), "outside")); err == nil {
		t.Fatal("accepted absolute worktree path")
	}
}

func TestResolveManagedWorktreePathRejectsSymlinkedParent(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	a := &app.App{Repo: &repo.Repository{Root: root}}
	if _, err := resolveManagedWorktreePath(a, "linked/child"); err == nil {
		t.Fatal("accepted symlinked worktree parent")
	}
}

func TestResolveManagedWorktreePathAllowsSafeNestedPath(t *testing.T) {
	root := t.TempDir()
	a := &app.App{Repo: &repo.Repository{Root: root}}
	got, err := resolveManagedWorktreePath(a, "linked/child")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "linked", "child")
	if got != want {
		t.Fatalf("resolved path = %q, want %q", got, want)
	}
}
