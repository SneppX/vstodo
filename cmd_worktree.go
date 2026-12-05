package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vstodo/internal/app"
	"vstodo/internal/commit"
)

// cmdWorktree manages multiple working trees.
func cmdWorktree(a *app.App, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: vstodo worktree <add|list|remove|lock|unlock> ...")
	}
	switch args[0] {
	case "add":
		return worktreeAdd(a, args[1:])
	case "list":
		return worktreeList(a)
	case "remove":
		return worktreeRemove(a, args[1:])
	case "lock":
		return worktreeLock(a, args[1:])
	case "unlock":
		return worktreeUnlock(a, args[1:])
	default:
		return fmt.Errorf("unknown worktree subcommand '%s'", args[0])
	}
}

func worktreeDir(a *app.App) string {
	return filepath.Join(a.Repo.GitDir, "worktrees")
}

func worktreeLockFile(a *app.App, relPath string) string {
	return filepath.Join(worktreeDir(a), filepath.FromSlash(relPath)+".locked")
}

func worktreeAdd(a *app.App, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: vstodo worktree add <path> <commit-ish>")
	}
	relPath := args[0]
	target := args[1]

	id, err := resolveCommitish(a, target)
	if err != nil {
		return err
	}
	obj, err := a.Store.Load(id)
	if err != nil {
		return err
	}
	c, err := commit.Parse(id, obj.Data)
	if err != nil {
		return err
	}

	absPath, err := resolveManagedWorktreePath(a, relPath)
	if err != nil {
		return fmt.Errorf("worktree add: %w", err)
	}
	// A worktree destination must be absent or an empty real directory. Never
	// overwrite user files when creating a linked working tree.
	if info, statErr := os.Lstat(absPath); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("worktree destination is not a real directory: %s", absPath)
		}
		entries, readErr := os.ReadDir(absPath)
		if readErr != nil {
			return readErr
		}
		if len(entries) != 0 {
			return fmt.Errorf("worktree destination is not empty: %s", absPath)
		}
	} else if !os.IsNotExist(statErr) {
		return statErr
	} else if err := os.MkdirAll(absPath, 0o755); err != nil {
		return err
	}

	// Validate every tree path before writing any blob. Repository objects may
	// be imported from untrusted sources, so tree names are not filesystem-safe
	// merely because they came from a parsed tree.
	tm, err := treeToMap(a, c.Tree, "")
	if err != nil {
		return err
	}
	for path := range tm {
		if _, err := worktreeFilePath(absPath, path); err != nil {
			return fmt.Errorf("unsafe path in worktree tree: %w", err)
		}
		if filepath.Clean(filepath.FromSlash(path)) == ".vstodo" ||
			strings.HasPrefix(filepath.Clean(filepath.FromSlash(path)), ".vstodo"+string(filepath.Separator)) {
			return fmt.Errorf("commit tree uses reserved worktree metadata path %q", path)
		}
	}
	for path, bid := range tm {
		data, err := readBlob(a, bid)
		if err != nil {
			return err
		}
		full, err := worktreeFilePath(absPath, path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			return err
		}
	}

	wtDir := worktreeDir(a)
	if err := os.MkdirAll(wtDir, 0o755); err != nil {
		return err
	}
	wtAdmin := filepath.Join(wtDir, "worktrees-admin")
	var entries []string
	if b, readErr := os.ReadFile(wtAdmin); readErr == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 && filepath.Clean(filepath.FromSlash(parts[0])) == filepath.Clean(filepath.FromSlash(relPath)) {
				return fmt.Errorf("worktree already registered: %s", relPath)
			}
			entries = append(entries, line)
		}
	} else if !os.IsNotExist(readErr) {
		return readErr
	}
	entries = append(entries, relPath+"="+id.Hex())

	// Write linked-worktree metadata before publishing the admin entry. A
	// failed metadata write therefore cannot leave a registered half-worktree.
	metaDir := filepath.Join(absPath, ".vstodo")
	if err := os.Mkdir(metaDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(metaDir, "gitdir"), []byte(a.Repo.GitDir+"\n"), 0o644); err != nil {
		return err
	}

	var buf strings.Builder
	for i, entry := range entries {
		if i > 0 {
			buf.WriteByte('\n')
		}
		buf.WriteString(entry)
	}
	buf.WriteByte('\n')
	tmp, err := os.CreateTemp(wtDir, "worktrees-admin-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.WriteString(buf.String()); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, wtAdmin); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	fmt.Printf("Preparing worktree %s (new branch)\nHEAD is now %s\n", relPath, id.Hex()[:7])
	return nil
}

func worktreeList(a *app.App) error {
	wtAdmin := filepath.Join(a.Repo.GitDir, "worktrees", "worktrees-admin")
	b, err := os.ReadFile(wtAdmin)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No linked working trees.")
			return nil
		}
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		if len(parts[1]) < 7 {
			return fmt.Errorf("worktree: malformed admin entry for %s", parts[0])
		}
		fmt.Printf("%s\t%s\n", parts[0], parts[1][:7])
	}
	return nil
}

func worktreeRemove(a *app.App, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: vstodo worktree remove <path>")
	}
	relPath := args[0]
	absPath, err := resolveManagedWorktreePath(a, relPath)
	if err != nil {
		return fmt.Errorf("worktree remove: %w", err)
	}

	wtAdmin := filepath.Join(a.Repo.GitDir, "worktrees", "worktrees-admin")
	b, err := os.ReadFile(wtAdmin)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no such worktree: %s", relPath)
		}
		return err
	}
	var kept []string
	found := false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 && parts[0] == relPath {
			found = true
			continue
		}
		kept = append(kept, line)
	}
	if !found {
		return fmt.Errorf("no such worktree: %s", relPath)
	}
	lockedFile := worktreeLockFile(a, relPath)
	if _, err := os.Lstat(lockedFile); err == nil {
		return fmt.Errorf("worktree %s is locked", relPath)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect worktree lock: %w", err)
	}
	var buf strings.Builder
	for i, e := range kept {
		if i > 0 {
			buf.WriteByte('\n')
		}
		buf.WriteString(e)
	}
	if len(kept) > 0 {
		buf.WriteByte('\n')
	}
	if err := os.WriteFile(wtAdmin, []byte(buf.String()), 0o644); err != nil {
		return err
	}
	// Remove .vstodo metadata and the directory (only if empty of tracked content we created).
	_ = os.RemoveAll(filepath.Join(absPath, ".vstodo"))
	if err := os.Remove(absPath); err != nil && !os.IsNotExist(err) {
		// Directory may not be empty; that's acceptable.
	}
	fmt.Printf("Removed worktree %s\n", relPath)
	return nil
}

func worktreeLock(a *app.App, args []string) error {
	return worktreeLockState(a, args, true)
}

func worktreeUnlock(a *app.App, args []string) error {
	return worktreeLockState(a, args, false)
}

func worktreeLockState(a *app.App, args []string, lock bool) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: vstodo worktree lock|unlock <path>")
	}
	relPath := args[0]
	if _, err := resolveManagedWorktreePath(a, relPath); err != nil {
		return fmt.Errorf("worktree lock: %w", err)
	}
	lockedFile := worktreeLockFile(a, relPath)
	if lock {
		if err := os.MkdirAll(filepath.Dir(lockedFile), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(lockedFile, []byte("locked\n"), 0o644); err != nil {
			return err
		}
		fmt.Printf("Locked worktree %s\n", relPath)
	} else {
		_ = os.Remove(lockedFile)
		fmt.Printf("Unlocked worktree %s\n", relPath)
	}
	return nil
}


// worktreeFilePath validates a repository tree path and ensures its resolved
// destination remains beneath the linked worktree root.
func worktreeFilePath(root, treePath string) (string, error) {
	if treePath == "" || strings.ContainsRune(treePath, 0) || strings.Contains(treePath, "\\") || filepath.IsAbs(treePath) {
		return "", fmt.Errorf("invalid tree path %q", treePath)
	}
	clean := filepath.Clean(filepath.FromSlash(treePath))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("tree path escapes worktree: %q", treePath)
	}
	full := filepath.Join(root, clean)
	rel, err := filepath.Rel(root, full)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("tree path escapes worktree: %q", treePath)
	}
	return full, nil
}

// resolveManagedWorktreePath confines linked worktree paths to the primary
// repository and rejects symlinked path components. This validation is shared
// by add, remove, lock and unlock so metadata paths cannot escape the repo.
func resolveManagedWorktreePath(a *app.App, relPath string) (string, error) {
	if relPath == "" || filepath.IsAbs(relPath) || strings.ContainsRune(relPath, 0) {
		return "", fmt.Errorf("invalid worktree path %q", relPath)
	}
	root, err := filepath.Abs(a.Repo.Root)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}
	clean := filepath.Clean(filepath.FromSlash(relPath))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("worktree path must name a child of the repository")
	}
	target := filepath.Join(root, clean)
	relative, err := filepath.Rel(root, target)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("worktree path escapes the repository")
	}
	current := root
	parts := strings.Split(relative, string(filepath.Separator))
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if os.IsNotExist(statErr) {
			break
		}
		if statErr != nil {
			return "", fmt.Errorf("inspect worktree path: %w", statErr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("worktree path contains symlink %q", current)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return "", fmt.Errorf("worktree path component %q is not a directory", current)
		}
	}
	return target, nil
}
