package repo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindResolvesLinkedWorktreeGitDir(t *testing.T) {
	t.Setenv(EnvOverride, "")
	primaryRoot := t.TempDir()
	primary, err := Init(primaryRoot)
	if err != nil {
		t.Fatal(err)
	}

	linkedRoot := t.TempDir()
	linkedMeta := filepath.Join(linkedRoot, DefaultDir)
	if err := os.MkdirAll(linkedMeta, 0o755); err != nil {
		t.Fatal(err)
	}
	pointer := filepath.Join(linkedMeta, "gitdir")
	if err := os.WriteFile(pointer, []byte(primary.GitDir+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	start := filepath.Join(linkedRoot, "nested", "directory")
	if err := os.MkdirAll(start, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Find(start)
	if err != nil {
		t.Fatal(err)
	}
	if got.Root != linkedRoot {
		t.Fatalf("repository root = %q, want linked root %q", got.Root, linkedRoot)
	}
	if got.GitDir != primary.GitDir {
		t.Fatalf("git dir = %q, want primary git dir %q", got.GitDir, primary.GitDir)
	}
}

func TestFindRejectsSymlinkedLinkedWorktreePointer(t *testing.T) {
	t.Setenv(EnvOverride, "")
	root := t.TempDir()
	meta := filepath.Join(root, DefaultDir)
	if err := os.MkdirAll(meta, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "gitdir")
	if err := os.WriteFile(target, []byte(t.TempDir()+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(meta, "gitdir")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Find(root); err == nil {
		t.Fatal("Find accepted a symlinked linked-worktree pointer")
	}
}

func TestFindRejectsInvalidLinkedWorktreePointers(t *testing.T) {
	t.Setenv(EnvOverride, "")
	for _, tc := range []struct {
		name string
		data string
	}{
		{name: "empty"},
		{name: "relative", data: ".vstodo"},
		{name: "missing target", data: filepath.Join(t.TempDir(), "missing")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			meta := filepath.Join(root, DefaultDir)
			if err := os.MkdirAll(meta, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(meta, "gitdir"), []byte(tc.data+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Find(root); err == nil {
				t.Fatal("Find accepted an invalid linked-worktree pointer")
			}
		})
	}
}

func TestFindRejectsLinkedWorktreeTargetWithoutRepositoryMetadata(t *testing.T) {
	t.Setenv(EnvOverride, "")
	root := t.TempDir()
	meta := filepath.Join(root, DefaultDir)
	if err := os.MkdirAll(meta, 0o755); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if err := os.WriteFile(filepath.Join(meta, "gitdir"), []byte(target+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(root); err == nil {
		t.Fatal("Find accepted a target without repository metadata")
	}
}
