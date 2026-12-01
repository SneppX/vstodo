package ref

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/sha1"
)

func TestParsePackedRefs(t *testing.T) {
	first := sha1.Digest{1}
	peeled := sha1.Digest{2}
	second := sha1.Digest{3}
	data := []byte("# pack-refs with: peeled fully-peeled sorted\n" +
		first.Hex() + " refs/heads/main\n" +
		"^" + peeled.Hex() + "\n" +
		second.Hex() + " refs/tags/v1.0.0\n")
	got, err := parsePackedRefs(data)
	if err != nil {
		t.Fatalf("parsePackedRefs: %v", err)
	}
	if len(got) != 2 || got["refs/heads/main"] != first || got["refs/tags/v1.0.0"] != second {
		t.Fatalf("parsed refs = %#v", got)
	}
}

func TestParsePackedRefsRejectsMalformedInput(t *testing.T) {
	valid := sha1.Digest{1}.Hex()
	tests := []struct {
		name string
		data string
	}{
		{name: "short object ID", data: "abc refs/heads/main\n"},
		{name: "missing separator", data: valid + "refs/heads/main\n"},
		{name: "invalid ref name", data: valid + " ../escape\n"},
		{name: "duplicate ref", data: valid + " refs/heads/main\n" + valid + " refs/heads/main\n"},
		{name: "orphan peeled ID", data: "^" + valid + "\n"},
		{name: "invalid peeled ID", data: valid + " refs/tags/v1\n^bad\n"},
		{name: "peeled branch", data: valid + " refs/heads/main\n^" + valid + "\n"},
		{name: "peeled remote-tracking ref", data: valid + " refs/remotes/origin/main\n^" + valid + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parsePackedRefs([]byte(tt.data)); err == nil {
				t.Fatal("parsePackedRefs accepted malformed input")
			}
		})
	}
}

func TestReadPackedRefsMissingFile(t *testing.T) {
	refs, err := readPackedRefs(t.TempDir())
	if err != nil {
		t.Fatalf("read missing packed-refs: %v", err)
	}
	if len(refs) != 0 {
		t.Fatalf("refs = %#v, want empty", refs)
	}
}

func TestReadPackedRefsRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "packed-refs")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := readPackedRefs(root); err == nil {
		t.Fatal("readPackedRefs followed a symlink")
	}
}
