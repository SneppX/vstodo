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

// metadataDirName returns a safe single-component metadata directory name.
// VSTODO_DIR is a name, not an arbitrary path: allowing separators or dot
// components would let repository discovery and initialization escape Root.
func metadataDirName() (string, error) {
	dir := os.Getenv(EnvOverride)
	if dir == "" {
		return DefaultDir, nil
	}
	if dir == "." || dir == ".." ||
		filepath.IsAbs(dir) || filepath.VolumeName(dir) != "" ||
		filepath.Clean(dir) != dir || strings.ContainsAny(dir, "/\\:") {
		return "", fmt.Errorf("repo: %s must be a single directory name, got %q", EnvOverride, dir)
	}
	return dir, nil
}

// ensureRealDirectory creates path if absent and rejects symlinks and
// non-directory entries. Callers must validate each parent component first.
func ensureRealDirectory(path string) error {
	if err := os.Mkdir(path, 0o755); err != nil && !os.IsExist(err) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("repo: refusing unsafe metadata directory %s", path)
	}
	return nil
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

	for {
		candidate := filepath.Join(cur, dir)
		info, statErr := os.Lstat(candidate)
		if statErr == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("repo: refusing symlinked metadata directory %s", candidate)
			}
			if info.IsDir() {
				return &Repository{Root: cur, GitDir: candidate}, nil
			}
		} else if !os.IsNotExist(statErr) {
			return nil, fmt.Errorf("repo: inspect metadata directory %s: %w", candidate, statErr)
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
	gitDir := filepath.Join(abs, dir)
	if err := ensureRealDirectory(gitDir); err != nil {
		return nil, err
	}

	// Create each metadata directory component separately so a pre-existing
	// symlink such as refs -> an external directory is never traversed.
	for _, sub := range []string{"objects", "refs/heads", "refs/tags"} {
		current := gitDir
		for _, component := range strings.Split(sub, string(filepath.Separator)) {
			current = filepath.Join(current, component)
			if err := ensureRealDirectory(current); err != nil {
				return nil, err
			}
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
