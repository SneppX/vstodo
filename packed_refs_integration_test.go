package ref

import (
	"os"
	"path/filepath"
	"testing"

	"vstodo/internal/sha1"
)

func TestStoreReadsPackedRefsAndResolvesSymbolicHEAD(t *testing.T) {
	gitDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(gitDir, "packed-refs"), []byte(
		"# pack-refs with: peeled fully-peeled\n"+
			sha1.Digest{1}.Hex()+" refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	store := NewStore(gitDir)
	got, err := store.Head()
	if err != nil {
		t.Fatalf("Head: %v", err)
	}
	if got != (sha1.Digest{1}) {
		t.Fatalf("Head = %s, want %s", got.Hex(), (sha1.Digest{1}).Hex())
	}
}

func TestListRefsMergesPackedAndLooseRefs(t *testing.T) {
	gitDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(gitDir, "refs", "heads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "packed-refs"), []byte(
		"# pack-refs with: sorted\n"+
			sha1.Digest{1}.Hex()+" refs/heads/main\n"+
			sha1.Digest{2}.Hex()+" refs/tags/v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "refs", "heads", "main"), []byte((sha1.Digest{3}).Hex()+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "refs", "heads", "dev"), []byte((sha1.Digest{4}).Hex()+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	refs, err := NewStore(gitDir).ListRefs()
	if err != nil {
		t.Fatalf("ListRefs: %v", err)
	}
	if refs["refs/heads/main"] != (sha1.Digest{3}) {
		t.Fatalf("loose ref did not override packed ref: %#v", refs)
	}
	if refs["refs/heads/dev"] != (sha1.Digest{4}) || refs["refs/tags/v1"] != (sha1.Digest{2}) {
		t.Fatalf("packed and loose refs missing: %#v", refs)
	}
}

func TestUpdateRefUsesPackedValueForCompareAndSwap(t *testing.T) {
	gitDir := t.TempDir()
	branchDir := filepath.Join(gitDir, "refs", "heads")
	if err := os.MkdirAll(branchDir, 0o755); err != nil {
		t.Fatal(err)
	}
	current := sha1.Digest{5}
	next := sha1.Digest{6}
	if err := os.WriteFile(filepath.Join(gitDir, "packed-refs"), []byte(
		current.Hex()+" refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	store := NewStore(gitDir)
	if err := store.UpdateRef("refs/heads/main", &current, next); err != nil {
		t.Fatalf("UpdateRef packed ref: %v", err)
	}
	got, err := store.ReadRef("refs/heads/main")
	if err != nil {
		t.Fatalf("ReadRef after update: %v", err)
	}
	if got != next {
		t.Fatalf("updated ref = %s, want %s", got.Hex(), next.Hex())
	}
}
