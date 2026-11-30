// Package main shared helpers for vstodo commands.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"vstodo/internal/app"
	"vstodo/internal/commit"
	"vstodo/internal/object"
	"vstodo/internal/repo"
	"vstodo/internal/sha1"
	"vstodo/internal/tree"
)

// readBlob returns the content of the blob object at id.
func readBlob(a *app.App, id sha1.Digest) ([]byte, error) {
	obj, err := a.Store.Load(id)
	if err != nil {
		return nil, err
	}
	if obj.Type != object.BlobType {
		return nil, fmt.Errorf("object %s is not a blob", id.Hex())
	}
	return obj.Data, nil
}

type ignorePattern struct {
	pattern string
	dirOnly bool
	negated bool
	base    bool
}

func loadIgnorePatterns(root string) []ignorePattern {
	data, err := os.ReadFile(filepath.Join(root, ".vstodoignore"))
	if err != nil {
		return nil
	}
	var out []ignorePattern
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		negated := strings.HasPrefix(line, "!")
		if negated {
			line = line[1:]
		}
		dirOnly := strings.HasSuffix(line, "/")
		if dirOnly {
			line = strings.TrimRight(line, "/")
		}
		line = filepath.ToSlash(line)
		line = strings.TrimPrefix(line, "./")
		if line == "" {
			continue
		}
		out = append(out, ignorePattern{
			pattern: line,
			dirOnly: dirOnly,
			negated: negated,
			base:    !strings.Contains(line, "/"),
		})
	}
	return out
}

func matchIgnore(pattern, name string) bool {
	matched, err := path.Match(pattern, name)
	return err == nil && matched
}

func isIgnored(patterns []ignorePattern, rel string, isDir bool) bool {
	rel = filepath.ToSlash(rel)
	base := path.Base(rel)
	ignored := false
	for _, p := range patterns {
		if p.dirOnly && !isDir {
			continue
		}
		var matched bool
		if p.base {
			matched = matchIgnore(p.pattern, base)
		} else {
			matched = matchIgnore(p.pattern, rel)
		}
		if matched {
			ignored = !p.negated
		}
	}
	return ignored
}

// walkFiles returns all regular files under root, relative paths.
func walkFiles(root string) ([]string, error) {
	var out []string
	metadataDir := os.Getenv(repo.EnvOverride)
	if metadataDir == "" {
		metadataDir = repo.DefaultDir
	}
	metadataPath := filepath.Join(root, metadataDir)
	metadataRel, relErr := filepath.Rel(root, metadataPath)
	excludeMetadata := relErr == nil && metadataRel != "." && metadataRel != ".." &&
		!strings.HasPrefix(metadataRel, ".."+string(filepath.Separator)) && !filepath.IsAbs(metadataRel)
	metadataRel = filepath.ToSlash(filepath.Clean(metadataRel))

	patterns := loadIgnorePatterns(root)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Type()&fs.ModeSymlink != 0 {
			// Report the link itself, never recurse through or read its target.
			out = append(out, rel)
			return nil
		}
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if rel == ".git" {
				return fs.SkipDir
			}
			if excludeMetadata && rel == metadataRel {
				return fs.SkipDir
			}
			if isIgnored(patterns, rel, true) {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(rel, ".git/") {
			return nil
		}
		if excludeMetadata && strings.HasPrefix(rel, metadataRel+"/") {
			return nil
		}
		if isIgnored(patterns, rel, false) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("walk: unsupported non-regular file: %s", rel)
		}
		out = append(out, rel)
		return nil
	})
	return out, err
}

// buildTreeFromIndex recursively builds tree objects from the index and returns the root tree id.
func buildTreeFromIndex(a *app.App, entries map[string]sha1.Digest, prefix string) (sha1.Digest, error) {
	// Group entries by top-level component.
	type dirEntry struct {
		mode string
		name string
		id   sha1.Digest
	}
	subdirs := make(map[string]map[string]sha1.Digest)
	var tops []dirEntry
	for path, id := range entries {
		rel := strings.TrimPrefix(path, prefix)
		rel = strings.TrimLeft(rel, "/")
		parts := strings.SplitN(rel, "/", 2)
		name := parts[0]
		if len(parts) == 1 {
			tops = append(tops, dirEntry{mode: "100644", name: name, id: id})
		} else {
			sub := parts[0]
			if subdirs[sub] == nil {
				subdirs[sub] = make(map[string]sha1.Digest)
			}
			subdirs[sub][prefix+rel] = id
		}
	}
	var te []tree.Entry
	for _, t := range tops {
		te = append(te, tree.Entry{Mode: t.mode, Name: t.name, ID: t.id})
	}
	for sub, subents := range subdirs {
		subID, err := buildTreeFromIndex(a, subents, prefix+sub+"/")
		if err != nil {
			return sha1.Zero, err
		}
		te = append(te, tree.Entry{Mode: "040000", Name: sub, ID: subID})
	}
	t := &tree.Tree{Entries: te}
	data := t.Marshal()
	if _, err := a.Store.Store(&object.Object{Type: object.TreeType, Data: data}); err != nil {
		return sha1.Zero, err
	}
	return object.HashTree(data), nil
}

// treeToMap flattens a tree object into path->blob id, recursing into subtrees.
func treeToMap(a *app.App, id sha1.Digest, prefix string) (map[string]sha1.Digest, error) {
	obj, err := a.Store.Load(id)
	if err != nil {
		return nil, err
	}
	if obj.Type != object.TreeType {
		return nil, fmt.Errorf("object %s is not a tree", id.Hex())
	}
	t, err := tree.Parse(id, obj.Data)
	if err != nil {
		return nil, err
	}
	out := make(map[string]sha1.Digest)
	for _, e := range t.Entries {
		p := prefix + e.Name
		if e.Mode == "040000" || e.Mode == "40000" {
			sub, err := treeToMap(a, e.ID, p+"/")
			if err != nil {
				return nil, err
			}
			for k, v := range sub {
				out[k] = v
			}
		} else {
			out[p] = e.ID
		}
	}
	return out, nil
}

// currentCommitID resolves HEAD to a commit id.
func currentCommitID(a *app.App) (sha1.Digest, error) {
	return a.Refs.Head()
}

// ensureIndexFromHEAD upgrades repositories created by older VSTodo versions,
// which cleared the index after each commit, to a full-snapshot index.
func ensureIndexFromHEAD(a *app.App) error {
	if len(a.Index.Entries()) != 0 {
		return nil
	}
	marker := a.Repo.GitPath("index.snapshot-v1")
	if _, err := os.Stat(marker); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	headID, err := currentCommitID(a)
	if err != nil || headID == sha1.Zero {
		return nil
	}
	obj, err := a.Store.Load(headID)
	if err != nil {
		return err
	}
	if obj.Type != object.CommitType {
		return fmt.Errorf("HEAD %s does not point to a commit", headID.Hex())
	}
	parsed, err := commit.Parse(headID, obj.Data)
	if err != nil {
		return err
	}
	entries, err := treeToMap(a, parsed.Tree, "")
	if err != nil {
		return err
	}
	for path, id := range entries {
		a.Index.Add(path, id)
	}
	return nil
}

// worktreePath resolves a repository-relative path and rejects traversal or
// absolute paths. Tree objects and command arguments must never escape the
// working tree when used for filesystem operations.
func worktreePath(a *app.App, rel string) (string, error) {
	if rel == "" || filepath.IsAbs(rel) {
		return "", fmt.Errorf("invalid working-tree path %q", rel)
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("working-tree path escapes repository: %q", rel)
	}
	root, err := filepath.Abs(a.Repo.Root)
	if err != nil {
		return "", err
	}
	full := filepath.Join(root, clean)
	resolved, err := filepath.Rel(root, full)
	if err != nil || resolved == ".." || strings.HasPrefix(resolved, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("working-tree path escapes repository: %q", rel)
	}
	// Existing parent components must be real directories. In particular, do
	// not let an explicit add/read path traverse a symlink outside the worktree.
	parts := strings.Split(filepath.ToSlash(clean), "/")
	current := root
	for _, component := range parts[:len(parts)-1] {
		current = filepath.Join(current, filepath.FromSlash(component))
		info, statErr := os.Lstat(current)
		if os.IsNotExist(statErr) {
			break
		}
		if statErr != nil {
			return "", statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("refusing symlinked working-tree parent %s", current)
		}
		if !info.IsDir() {
			// A file may legitimately be replaced by a directory during reset
			// or checkout; it cannot be traversed as a parent yet.
			break
		}
	}
	return full, nil
}

// ensureWorktreeParents creates missing parent directories without traversing
// symlinks or non-directory components in the working tree.
func ensureWorktreeParents(a *app.App, rel string) (string, error) {
	full, err := worktreePath(a, rel)
	if err != nil {
		return "", err
	}
	root, err := filepath.Abs(a.Repo.Root)
	if err != nil {
		return "", err
	}
	rootInfo, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("working-tree root is not a real directory")
	}
	parent, err := filepath.Rel(root, filepath.Dir(full))
	if err != nil {
		return "", err
	}
	current := root
	if parent == "." {
		return full, nil
	}
	for _, component := range strings.Split(parent, string(filepath.Separator)) {
		current = filepath.Join(current, component)
		info, statErr := os.Lstat(current)
		if os.IsNotExist(statErr) {
			if err := os.Mkdir(current, 0o755); err != nil && !os.IsExist(err) {
				return "", err
			}
			info, statErr = os.Lstat(current)
		}
		if statErr != nil {
			return "", statErr
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("refusing unsafe working-tree parent %s", current)
		}
	}
	return full, nil
}

// writeFile atomically replaces a working-tree file without following a
// symlink at the destination. Parent components are checked before writing.
func writeFile(a *app.App, rel string, data []byte) error {
	full, err := ensureWorktreeParents(a, rel)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".vstodo-write-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if info, err := os.Lstat(full); err == nil {
		if info.IsDir() || (!info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0) {
			return fmt.Errorf("refusing to replace non-file working-tree path %s", full)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Rename(tmpPath, full)
}

// removeFile deletes a working-tree file or symlink itself if present.
func removeFile(a *app.App, rel string) error {
	full, err := ensureWorktreeParents(a, rel)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
