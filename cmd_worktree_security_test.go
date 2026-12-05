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
	for _, candidate := range []string{"..", "../outside", "nested/../../outside", ".", "bad=name", "bad\\path", "bad\npath", "C:relative"} {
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

func TestWorktreeRemoveRejectsLockedWorktree(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".vstodo")
	linkedPath := filepath.Join(root, "linked")
	if err := os.MkdirAll(linkedPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(gitDir, "worktrees"), 0o755); err != nil {
		t.Fatal(err)
	}
	adminPath := filepath.Join(gitDir, "worktrees", "worktrees-admin")
	adminContents := "linked=0123456789abcdef0123456789abcdef01234567\n"
	if err := os.WriteFile(adminPath, []byte(adminContents), 0o644); err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(gitDir, "worktrees", "linked.locked")
	if err := os.WriteFile(lockPath, []byte("locked\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := &app.App{Repo: &repo.Repository{Root: root, GitDir: gitDir}}
	if err := worktreeRemove(a, []string{"linked"}); err == nil {
		t.Fatal("worktreeRemove succeeded for a locked worktree")
	}
	got, err := os.ReadFile(adminPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != adminContents {
		t.Fatalf("worktree admin changed after rejected removal: %q", got)
	}
	if _, err := os.Stat(linkedPath); err != nil {
		t.Fatalf("locked worktree directory was changed: %v", err)
	}
}
