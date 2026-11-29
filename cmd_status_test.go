package main

import (
	"testing"

	"vstodo/internal/app"
)

func TestCmdStatusOnEmptyRepository(t *testing.T) {
	a, err := app.Init(t.TempDir())
	if err != nil {
		t.Fatalf("initialize repository: %v", err)
	}
	if err := cmdStatus(a, nil); err != nil {
		t.Fatalf("status in an empty repository: %v", err)
	}
}
