package main

import (
	"testing"

	"vstodo/internal/commit"
)

func TestMergeBaseFindsSharedParent(t *testing.T) {
	a, _, oursID, theirsID := makeMergeFixture(t,
		map[string]string{"base.txt": "base\n"},
		map[string]string{"ours.txt": "ours\n"},
		map[string]string{"theirs.txt": "theirs\n"},
	)

	oursObject, err := a.Store.Load(oursID)
	if err != nil {
		t.Fatal(err)
	}
	oursCommit, err := commit.Parse(oursID, oursObject.Data)
	if err != nil {
		t.Fatal(err)
	}
	if len(oursCommit.Parents) != 1 {
		t.Fatalf("ours commit has %d parents, want 1", len(oursCommit.Parents))
	}

	got, err := findMergeBase(a, oursID, theirsID)
	if err != nil {
		t.Fatalf("findMergeBase: %v", err)
	}
	if got != oursCommit.Parents[0] {
		t.Fatalf("merge base = %s, want %s", got.Hex(), oursCommit.Parents[0].Hex())
	}
}

func TestMergeBaseCommandResolvesBranches(t *testing.T) {
	a, _, _, _ := makeMergeFixture(t,
		map[string]string{"base.txt": "base\n"},
		map[string]string{"ours.txt": "ours\n"},
		map[string]string{"theirs.txt": "theirs\n"},
	)
	if err := cmdMergeBase(a, []string{"main", "feature"}); err != nil {
		t.Fatalf("cmdMergeBase: %v", err)
	}
}

func TestMergeBaseCommandRequiresTwoArguments(t *testing.T) {
	a, _, _, _ := makeMergeFixture(t,
		map[string]string{"base.txt": "base\n"},
		map[string]string{"ours.txt": "ours\n"},
		map[string]string{"theirs.txt": "theirs\n"},
	)
	if err := cmdMergeBase(a, []string{"main"}); err == nil {
		t.Fatal("cmdMergeBase accepted one argument")
	}
}
