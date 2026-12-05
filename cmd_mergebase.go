package main

import (
	"fmt"

	"vstodo/internal/app"
)

// cmdMergeBase prints the best common ancestor of two commit-ish arguments.
func cmdMergeBase(a *app.App, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: vstodo merge-base <commit> <commit>")
	}

	left, err := resolveCommitish(a, args[0])
	if err != nil {
		return fmt.Errorf("merge-base: resolve %q: %w", args[0], err)
	}
	right, err := resolveCommitish(a, args[1])
	if err != nil {
		return fmt.Errorf("merge-base: resolve %q: %w", args[1], err)
	}

	base, err := findMergeBase(a, left, right)
	if err != nil {
		return fmt.Errorf("merge-base: %w", err)
	}
	fmt.Println(base.Hex())
	return nil
}
