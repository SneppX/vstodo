package repo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitRejectsUnsafeMetadataDirectoryNames(t *testing.T) {
	for _, value := range []string{"..", ".", "../outside", "/tmp/vstodo", `C:\\outside`} {
		t.Run(value, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, "repo")
			if err := os.Mkdir(root, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv(EnvOverride, value)
			if _, err := Init(root); err == nil {
				t.Fatalf("Init accepted unsafe %s=%q", EnvOverride, value)
			}
			if _, err := os.Stat(filepath.Join(base, "outside")); !os.IsNotExist(err) {
				t.Fatalf("unsafe metadata path was created: %v", err)
			}
		})
	}
}

func TestFindRejectsUnsafeMetadataDirectoryNames(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	outside := filepath.Join(base, "outside")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(outside, DefaultDir), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvOverride, "../outside")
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

func TestInitAndFindSupportNestedMetadataDirectory(t *testing.T) {
	t.Setenv(EnvOverride, ".metadata/vstodo")
	root := t.TempDir()
	initialized, err := Init(root)
	if err != nil {
		t.Fatalf("Init rejected valid nested metadata path: %v", err)
	}
	if want := filepath.Join(root, ".metadata", "vstodo"); initialized.GitDir != want {
		t.Fatalf("GitDir = %q, want %q", initialized.GitDir, want)
	}
	found, err := Find(root)
	if err != nil {
		t.Fatalf("Find failed for nested metadata path: %v", err)
	}
	if found.GitDir != initialized.GitDir {
		t.Fatalf("Find GitDir = %q, want %q", found.GitDir, initialized.GitDir)
	}
}

func TestInitRejectsSymlinkedNestedMetadataParent(t *testing.T) {
	t.Setenv(EnvOverride, ".metadata/vstodo")
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".metadata")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Init(root); err == nil {
		t.Fatal("Init accepted a symlinked metadata parent")
	}
	if _, err := os.Stat(filepath.Join(outside, "vstodo")); !os.IsNotExist(err) {
		t.Fatalf("Init wrote through metadata parent symlink: %v", err)
	}
}

func TestInitAndFindSupportNativeNestedMetadataDirectory(t *testing.T) {
	metadataDir := filepath.Join(".metadata", "vstodo")
	t.Setenv(EnvOverride, metadataDir)
	root := t.TempDir()
	initialized, err := Init(root)
	if err != nil {
		t.Fatalf("Init rejected native nested metadata path %q: %v", metadataDir, err)
	}
	if want := filepath.Join(root, metadataDir); initialized.GitDir != want {
		t.Fatalf("GitDir = %q, want %q", initialized.GitDir, want)
	}
	found, err := Find(root)
	if err != nil {
		t.Fatalf("Find failed for native nested metadata path: %v", err)
	}
	if found.GitDir != initialized.GitDir {
		t.Fatalf("Find GitDir = %q, want %q", found.GitDir, initialized.GitDir)
	}
}
