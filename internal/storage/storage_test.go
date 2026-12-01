package storage

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/object"
)

func TestReadRegularFileEnforcesSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "object")
	if err := os.WriteFile(path, []byte("1234"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readRegularFile(path, 3); err == nil {
		t.Fatal("expected size-limit error")
	}
}

func TestReadRegularFileRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	if err := os.WriteFile(target, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := readRegularFile(link, 16); err == nil {
		t.Fatal("expected symlink rejection")
	}
}

func TestLooseStoreRejectsSymlinkedObject(t *testing.T) {
	objectsDir := filepath.Join(t.TempDir(), "objects")
	store := NewLooseStore(objectsDir)
	id := object.HashBlob([]byte("object"))
	prefix := filepath.Join(objectsDir, id.Hex()[:2])
	if err := os.MkdirAll(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(target, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(prefix, id.Hex()[2:])); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := store.Load(id); err == nil {
		t.Fatal("Load accepted a symlinked object")
	}
	if _, err := store.ReadRaw(id); err == nil {
		t.Fatal("ReadRaw accepted a symlinked object")
	}
	if _, err := store.Has(id); err == nil {
		t.Fatal("Has accepted a symlinked object")
	}
}

func TestLooseStoreRejectsSymlinkedObjectDirectory(t *testing.T) {
	objectsDir := filepath.Join(t.TempDir(), "objects")
	if err := os.Mkdir(objectsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	store := NewLooseStore(objectsDir)
	id := object.HashBlob([]byte("object"))
	targetDir := t.TempDir()
	if err := os.Symlink(targetDir, filepath.Join(objectsDir, id.Hex()[:2])); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := store.Store(&object.Object{Type: object.BlobType, Data: []byte("object")}); err == nil {
		t.Fatal("Store accepted a symlinked object prefix directory")
	}
}
