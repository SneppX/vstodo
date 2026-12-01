package storage

import (
	cryptosha1 "crypto/sha1"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/object"
	"vstodo/internal/packfile"
)

func TestPackStoreRejectsSymlinkedPackDirectory(t *testing.T) {
	root := t.TempDir()
	target := t.TempDir()
	packsDir := filepath.Join(root, "objects", "pack")
	if err := os.MkdirAll(filepath.Dir(packsDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, packsDir); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	store := NewPackStore(NewLooseStore(filepath.Join(root, "objects")), packsDir)
	obj := &object.Object{Type: object.BlobType, Data: []byte("symlinked pack directory")}
	packBytes, _, err := packfile.NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.StorePack(packBytes); err == nil {
		t.Fatal("StorePack accepted a symlinked pack directory")
	}
}

func TestPackStoreRejectsIndexWithoutMatchingPack(t *testing.T) {
	root := t.TempDir()
	packsDir := filepath.Join(root, "objects", "pack")
	store := NewPackStore(NewLooseStore(filepath.Join(root, "objects")), packsDir)
	obj := &object.Object{Type: object.BlobType, Data: []byte("missing pack companion")}
	packBytes, _, err := packfile.NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.StorePack(packBytes); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(packsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".pack" {
			if err := os.Remove(filepath.Join(packsDir, entry.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := store.AllObjects(); err == nil {
		t.Fatal("AllObjects accepted an index without its matching pack")
	}
}

func TestPackStoreRejectsIndexOffsetsThatDoNotMatchPack(t *testing.T) {
	root := t.TempDir()
	packsDir := filepath.Join(root, "objects", "pack")
	store := NewPackStore(NewLooseStore(filepath.Join(root, "objects")), packsDir)
	obj := &object.Object{Type: object.BlobType, Data: []byte("pack index offset mismatch")}
	packBytes, packSum, err := packfile.NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.StorePack(packBytes); err != nil {
		t.Fatal(err)
	}
	indexPath := filepath.Join(packsDir, "pack-"+packSum.Hex()+".idx")
	indexBytes, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	const offsetTableStart = 8 + 256*4 + 20 + 4
	binary.BigEndian.PutUint32(indexBytes[offsetTableStart:offsetTableStart+4], 13)
	checksumOffset := len(indexBytes) - 20
	checksum := cryptosha1.Sum(indexBytes[:checksumOffset])
	copy(indexBytes[checksumOffset:], checksum[:])
	if err := os.Chmod(indexPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(indexPath, indexBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	id := object.ComputeID(obj.Type, obj.Data)
	if _, err := store.Load(id); err == nil {
		t.Fatal("PackStore accepted an index offset that does not match the pack")
	}
}

func TestPackStoreRejectsSymlinkedObjectDirectory(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	objectsDir := filepath.Join(root, "objects")
	if err := os.Symlink(outside, objectsDir); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	store := NewPackStore(NewLooseStore(objectsDir), filepath.Join(objectsDir, "pack"))
	obj := &object.Object{Type: object.BlobType, Data: []byte("symlinked object directory")}
	packBytes, _, err := packfile.NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.StorePack(packBytes); err == nil {
		t.Fatal("StorePack accepted a symlinked object directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "pack")); !os.IsNotExist(err) {
		t.Fatalf("pack directory was created through symlink: %v", err)
	}
}
