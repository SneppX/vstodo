package repo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitRejectsUnsafeMetadataDirectoryNames(t *testing.T) {
	for _, value := range []string{"..", ".", "../outside", "nested/.vstodo", "/tmp/vstodo", `C:\outside`, `nested\metadata`} {
		t.Run(value, func(t *testing.T) {
			t.Setenv(EnvOverride, value)
			root := t.TempDir()
			if _, err := Init(root); err == nil {
				t.Fatalf("Init accepted unsafe %s=%q", EnvOverride, value)
			}
			if _, err := os.Stat(filepath.Join(root, "outside")); !os.IsNotExist(err) {
				t.Fatalf("unsafe metadata path was created: %v", err)
			}
		})
	}
}

func TestFindRejectsUnsafeMetadataDirectoryNames(t *testing.T) {
	t.Setenv(EnvOverride, "../outside")
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "..", "outside"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(root); err == nil {
		t.Fatal("Find accepted a metadata directory outside the working tree")
	}
}

func TestFindRejectsSymlinkedMetadataDirectory(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, DefaultDir)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Find(root); err == nil {
		t.Fatal("Find accepted a symlinked metadata directory")
	}
}

func TestInitRejectsSymlinkedMetadataDirectory(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, DefaultDir)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Init(root); err == nil {
		t.Fatal("Init accepted a symlinked metadata directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "HEAD")); !os.IsNotExist(err) {
		t.Fatalf("Init wrote through metadata symlink: %v", err)
	}
}

func TestInitRejectsSymlinkedMetadataSubdirectory(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, DefaultDir)
	outside := t.TempDir()
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(gitDir, "refs")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Init(root); err == nil {
		t.Fatal("Init accepted a symlinked refs directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "heads")); !os.IsNotExist(err) {
		t.Fatalf("Init wrote through refs symlink: %v", err)
	}
}
