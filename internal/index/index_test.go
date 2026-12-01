package index

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vstodo/internal/object"
)

func TestIndexSavesGitDIRCVersion2(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index")
	idx := NewIndex(path)
	id := object.HashBlob([]byte("object id"))
	idx.Add("src/main.go", id)
	idx.AddMode("bin/tool", id, 0100755)
	if err := idx.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data[:4]) != "DIRC" {
		t.Fatalf("signature = %q, want DIRC", data[:4])
	}
	if got := data[7]; got != 2 {
		t.Fatalf("version low byte = %d, want 2", got)
	}
	loaded := NewIndex(path)
	if err := loaded.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Get("src/main.go") != id {
		t.Fatal("blob ID did not round-trip")
	}
	if loaded.Mode("bin/tool") != 0100755 {
		t.Fatalf("executable mode = %o, want 100755", loaded.Mode("bin/tool"))
	}
}

func TestIndexLoadsLegacyTextAndMigratesOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index")
	id := object.HashBlob([]byte("legacy"))
	legacy := []byte(id.Hex() + "\tlegacy.txt\n")
	if err := os.WriteFile(path, legacy, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	idx := NewIndex(path)
	if err := idx.Load(); err != nil {
		t.Fatalf("Load legacy: %v", err)
	}
	if idx.Get("legacy.txt") != id {
		t.Fatal("legacy entry was not loaded")
	}
	if err := idx.Save(); err != nil {
		t.Fatalf("Save migrated index: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile migrated index: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("DIRC")) {
		t.Fatal("legacy index was not migrated to DIRC")
	}
}

func TestIndexRejectsChecksumCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index")
	idx := NewIndex(path)
	idx.Add("file.txt", object.HashBlob([]byte("file")))
	if err := idx.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	data[12] ^= 0xff
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("corrupt index: %v", err)
	}
	if err := NewIndex(path).Load(); err == nil {
		t.Fatal("Load accepted corrupted checksum")
	}
}

func TestIndexSaveHonorsExistingLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index")
	original := []byte("previous index")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".lock", []byte("another writer"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := NewIndex(path)
	idx.Add("file.txt", object.HashBlob([]byte("new content")))
	if err := idx.Save(); err == nil {
		t.Fatal("Save succeeded while another writer held the index lock")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("existing index was modified: %q", got)
	}
}

func TestIndexSaveRejectsStaleSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index")
	first := NewIndex(path)
	second := NewIndex(path)
	if err := first.Load(); err != nil {
		t.Fatal(err)
	}
	if err := second.Load(); err != nil {
		t.Fatal(err)
	}

	first.Add("first.txt", object.HashBlob([]byte("first")))
	if err := first.Save(); err != nil {
		t.Fatalf("first Save: %v", err)
	}
	second.Add("second.txt", object.HashBlob([]byte("second")))
	if err := second.Save(); !errors.Is(err, ErrConcurrentUpdate) {
		t.Fatalf("stale Save error = %v, want ErrConcurrentUpdate", err)
	}

	loaded := NewIndex(path)
	if err := loaded.Load(); err != nil {
		t.Fatal(err)
	}
	if !loaded.Contains("first.txt") || loaded.Contains("second.txt") {
		t.Fatalf("stale writer changed the index: entries = %v", loaded.Entries())
	}
}



type indexFixtureEntry struct {
	path  string
	mode  uint32
	flags uint16
}

func makeIndexFixture(entries ...indexFixtureEntry) []byte {
	var buf bytes.Buffer
	buf.WriteString(indexSignature)
	_ = binary.Write(&buf, binary.BigEndian, indexVersion)
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(entries)))
	for _, entry := range entries {
		start := buf.Len()
		fixed := make([]byte, fixedEntrySize)
		binary.BigEndian.PutUint32(fixed[24:28], entry.mode)
		buf.Write(fixed[:60])
		flags := entry.flags
		if flags == 0 {
			n := len(entry.path)
			if n > 0x0fff {
				n = 0x0fff
			}
			flags = uint16(n)
		}
		_ = binary.Write(&buf, binary.BigEndian, flags)
		buf.WriteString(entry.path)
		buf.WriteByte(0)
		padding := (8 - (buf.Len()-start)%8) % 8
		buf.Write(make([]byte, padding)...)
	}
	sum := sha1.Sum(buf.Bytes())
	buf.Write(sum[:])
	return buf.Bytes()
}

func TestValidIndexPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"file.txt", true},
		{"src/main.go", true},
		{"deep/nested/file", true},
		{"", false},
		{"/absolute", false},
		{"../escape", false},
		{"src/../escape", false},
		{"./file", false},
		{"src//file", false},
		{"C:/Windows/file", false},
		{"name\x00tail", false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := validIndexPath(tt.path); got != tt.want {
				t.Fatalf("validIndexPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestLoadBinaryRejectsUnsafeAndDuplicatePaths(t *testing.T) {
	tests := []struct {
		name    string
		entries []indexFixtureEntry
	}{
		{"parent traversal", []indexFixtureEntry{{"../escape", 0100644, 0}}},
		{"absolute path", []indexFixtureEntry{{"/etc/passwd", 0100644, 0}}},
		{"empty component", []indexFixtureEntry{{"src//file", 0100644, 0}}},
		{"duplicate path", []indexFixtureEntry{{"same", 0100644, 0}, {"same", 0100644, 0}}},
		{"unsupported mode", []indexFixtureEntry{{"file", 040000, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "index")
			if err := os.WriteFile(path, makeIndexFixture(tt.entries...), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := NewIndex(path).Load(); err == nil {
				t.Fatal("Load accepted invalid index")
			}
		})
	}
}

func TestLoadBinaryRejectsInvalidFlags(t *testing.T) {
	tests := []struct {
		name  string
		flags uint16
	}{
		{"extended flags", 0x4000 | 4},
		{"conflict stage", 0x1000 | 4},
		{"path length mismatch", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "index")
			data := makeIndexFixture(indexFixtureEntry{"file", 0100644, tt.flags})
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := NewIndex(path).Load(); err == nil {
				t.Fatal("Load accepted invalid flags")
			}
		})
	}
}

func TestLoadBinaryAcceptsLongPathLengthSentinel(t *testing.T) {
	longPath := strings.Repeat("a", 0x1000)
	path := filepath.Join(t.TempDir(), "index")
	data := makeIndexFixture(indexFixtureEntry{longPath, 0100644, 0})
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded := NewIndex(path)
	if err := loaded.Load(); err != nil {
		t.Fatalf("Load long path: %v", err)
	}
	if !loaded.Contains(longPath) {
		t.Fatal("long path was not loaded")
	}
}

func TestLoadBinaryRejectsNonZeroEntryPadding(t *testing.T) {
	data := makeIndexFixture(indexFixtureEntry{"ab", 0100644, 0})
	data[12+fixedEntrySize+3] = 1
	sum := sha1.Sum(data[:len(data)-20])
	copy(data[len(data)-20:], sum[:])
	path := filepath.Join(t.TempDir(), "index")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := NewIndex(path).Load(); err == nil {
		t.Fatal("Load accepted non-zero entry padding")
	}
}
