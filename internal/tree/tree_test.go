package tree

import (
	"bytes"
	"testing"

	"vstodo/internal/sha1"
)

func TestMarshalUsesGitCanonicalDirectoryModeAndOrdering(t *testing.T) {
	entries := []Entry{
		{Mode: "040000", Name: "foo", ID: sha1.Digest{1}},
		{Mode: "100644", Name: "foo.bar", ID: sha1.Digest{2}},
		{Mode: "100644", Name: "z.txt", ID: sha1.Digest{3}},
	}
	got := (&Tree{Entries: entries}).Marshal()

	var want bytes.Buffer
	want.WriteString("100644 foo.bar")
	want.WriteByte(0)
	want.Write(sha1.Digest{2}.Bytes())
	want.WriteString("40000 foo")
	want.WriteByte(0)
	want.Write(sha1.Digest{1}.Bytes())
	want.WriteString("100644 z.txt")
	want.WriteByte(0)
	want.Write(sha1.Digest{3}.Bytes())

	if !bytes.Equal(got, want.Bytes()) {
		t.Fatalf("Marshal() = %x, want %x", got, want.Bytes())
	}
}

func TestParseAcceptsLegacyDirectoryModeAndCanonicalizesIt(t *testing.T) {
	var raw bytes.Buffer
	raw.WriteString("040000 old")
	raw.WriteByte(0)
	raw.Write(sha1.Digest{7}.Bytes())

	parsed, err := Parse(sha1.Zero, raw.Bytes())
	if err != nil {
		t.Fatalf("Parse legacy tree: %v", err)
	}
	if len(parsed.Entries) != 1 {
		t.Fatalf("entry count = %d, want 1", len(parsed.Entries))
	}
	if parsed.Entries[0].Mode != "40000" {
		t.Fatalf("parsed mode = %q, want canonical 40000", parsed.Entries[0].Mode)
	}
	if !bytes.HasPrefix(parsed.Marshal(), []byte("40000 old\x00")) {
		t.Fatalf("Marshal did not canonicalize legacy mode: %x", parsed.Marshal())
	}
}

func TestParseAcceptsGitTreeModes(t *testing.T) {
	modes := []string{"100644", "100755", "40000", "120000", "160000"}
	var raw bytes.Buffer
	for i, mode := range modes {
		raw.WriteString(mode)
		raw.WriteString(" entry")
		raw.WriteByte(byte('a' + i))
		raw.WriteByte(0)
		raw.Write(sha1.Digest{byte(i + 1)}.Bytes())
	}
	parsed, err := Parse(sha1.Zero, raw.Bytes())
	if err != nil {
		t.Fatalf("Parse supported modes: %v", err)
	}
	if len(parsed.Entries) != len(modes) {
		t.Fatalf("entry count = %d, want %d", len(parsed.Entries), len(modes))
	}
}

func TestParseRejectsMalformedTreeEntries(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "missing NUL", data: []byte("100644 file")},
		{name: "missing object ID", data: []byte("100644 file\x00")},
		{name: "missing mode", data: append([]byte(" file\x00"), make([]byte, sha1.Size)...)},
		{name: "missing name", data: append([]byte("100644 \x00"), make([]byte, sha1.Size)...)},
		{name: "path separator in name", data: append([]byte("100644 dir/file\x00"), make([]byte, sha1.Size)...)},
		{name: "backslash path separator in name", data: append([]byte("100644 dir\\file\x00"), make([]byte, sha1.Size)...)},
		{name: "dot name", data: append([]byte("100644 .\x00"), make([]byte, sha1.Size)...)},
		{name: "invalid mode", data: append([]byte("999999 file\x00"), make([]byte, sha1.Size)...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(sha1.Zero, tt.data); err == nil {
				t.Fatal("Parse accepted malformed tree entry")
			}
		})
	}
}

func TestParseRejectsDuplicateNames(t *testing.T) {
	var raw bytes.Buffer
	for i := byte(1); i <= 2; i++ {
		raw.WriteString("100644 same")
		raw.WriteByte(0)
		raw.Write(sha1.Digest{i}.Bytes())
	}
	if _, err := Parse(sha1.Zero, raw.Bytes()); err == nil {
		t.Fatal("Parse accepted duplicate tree entry names")
	}
}
