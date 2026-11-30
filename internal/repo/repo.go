// Package repo provides repository root discovery, init, and path helpers.
// A vstodo repository lives under .vstodo (configurable via VSTODO_DIR).
package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultDir is the default repository directory name.
const DefaultDir = ".vstodo"

// EnvOverride is the environment variable that can override the dir name.
const EnvOverride = "VSTODO_DIR"

// Repository is a vstodo repository handle.
type Repository struct {
	Root   string // working tree root
	GitDir string // .vstodo directory path
}

// metadataDirName returns a safe repository-relative metadata path. Nested
// paths are supported, but absolute paths and traversal components are not.
func metadataDirName() (string, error) {
	dir := os.Getenv(EnvOverride)
	if dir == "" {
		return DefaultDir, nil
	}
	if dir == "." || dir == ".." || filepath.IsAbs(dir) ||
		filepath.VolumeName(dir) != "" || strings.ContainsAny(dir, "\\:") ||
		filepath.ToSlash(filepath.Clean(filepath.FromSlash(dir))) != dir {
		return "", fmt.Errorf("repo: %s must be a clean repository-relative path, got %q", EnvOverride, dir)
	}
	for _, component := range strings.Split(dir, "/") {
		if component == "" || component == "." || component == ".." {
			return "", fmt.Errorf("repo: %s contains an unsafe path component in %q", EnvOverride, dir)
		}
	}
	return dir, nil
}

// ensureDirectoryPath walks a relative directory path one component at a time.
// This prevents an existing symlink in any component from redirecting metadata
// operations outside the working tree.
func ensureDirectoryPath(root, relative string, create bool) (string, bool, error) {
	current := root
	for _, component := range strings.Split(filepath.ToSlash(relative), "/") {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) && create {
			if err := os.Mkdir(current, 0o755); err != nil && !os.IsExist(err) {
				return "", false, err
			}
			info, err = os.Lstat(current)
		}
		if os.IsNotExist(err) && !create {
			return "", false, nil
		}
		if err != nil {
			return "", false, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", false, fmt.Errorf("repo: refusing symlinked metadata directory %s", current)
		}
		if !info.IsDir() {
			if create {
				return "", false, fmt.Errorf("repo: metadata path component is not a directory: %s", current)
			}
			return "", false, nil
		}
	}
	return current, true, nil
}

// Find walks up from start looking for a VSTodo metadata directory.
func Find(start string) (*Repository, error) {
	dir, err := metadataDirName()
	if err != nil {
		return nil, err
	}
	cur, err := filepath.Abs(start)
	if err != nil {
		return nil, err
	}
	cur, err = filepath.EvalSymlinks(cur)
	if err != nil {
		return nil, err
	}

	for {
		candidate, found, inspectErr := ensureDirectoryPath(cur, dir, false)
		if inspectErr != nil {
			return nil, inspectErr
		}
		if found {
			return &Repository{Root: cur, GitDir: candidate}, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return nil, fmt.Errorf("not a vstodo repository")
}

// Init creates a new empty repository at root.
func Init(root string) (*Repository, error) {
	dir, err := metadataDirName()
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	gitDir, _, err := ensureDirectoryPath(abs, dir, true)
	if err != nil {
		return nil, err
	}

	// Create each metadata directory component separately so a pre-existing
	// symlink such as refs -> an external directory is never traversed.
	for _, sub := range []string{"objects", "refs/heads", "refs/tags"} {
		if _, _, err := ensureDirectoryPath(gitDir, sub, true); err != nil {
			return nil, err
		}
	}

	// HEAD points to refs/heads/main.
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(gitDir, "config"), []byte("[core]\n\trepositoryformatversion = 1\n\tsymlinks = false\n"), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(gitDir, "description"), []byte("vstodo repository\n"), 0o644); err != nil {
		return nil, err
	}
	return &Repository{Root: abs, GitDir: gitDir}, nil
}

// Path joins repo-root-relative pieces under the working tree.
func (r *Repository) Path(pieces ...string) string {
	return filepath.Join(append([]string{r.Root}, pieces...)...)
}

// GitPath joins pieces under .vstodo.
func (r *Repository) GitPath(pieces ...string) string {
	return filepath.Join(append([]string{r.GitDir}, pieces...)...)
}

// ObjectsDir returns .vstodo/objects.
func (r *Repository) ObjectsDir() string { return r.GitPath("objects") }

// RefPath returns .vstodo/refs/<namespace>/<name>.
func (r *Repository) RefPath(namespace, name string) string {
	return r.GitPath("refs", namespace, name)
}

// HeadPath returns .vstodo/HEAD.
func (r *Repository) HeadPath() string { return r.GitPath("HEAD") }

// IsBare reports whether the repo is bare.
func (r *Repository) IsBare() bool {
	return strings.HasSuffix(r.Root, DefaultDir) || r.Root == r.GitDir
}
