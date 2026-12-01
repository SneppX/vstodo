// Package ref manages HEAD, branches, and tags:
// .vstodo/refs/heads, .vstodo/refs/tags, and .vstodo/HEAD.
package ref

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"vstodo/internal/lockfile"
	"vstodo/internal/sha1"
)

// ErrNotFound is returned when a ref does not exist.
var ErrNotFound = errors.New("ref not found")

// ErrReferenceChanged indicates a reference no longer matches the expected value.
var ErrReferenceChanged = errors.New("reference changed")

// ErrLockExists indicates another writer owns the reference lock.
var ErrLockExists = lockfile.ErrLocked

// Store persists refs under a gitDir.
type Store struct {
	GitDir string
}

// NewStore opens the ref store under gitDir.
func NewStore(gitDir string) *Store { return &Store{GitDir: gitDir} }

// validateRefName rejects path traversal and invalid ref path components.
func validateRefName(name string) error {
	if name == "" || name == "@" || filepath.IsAbs(name) ||
		strings.ContainsAny(name, "\x00\\") || strings.Contains(name, "//") ||
		strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") ||
		strings.Contains(name, "..") || strings.Contains(name, "@{") ||
		strings.ContainsAny(name, " ~^:?*[") {
		return fmt.Errorf("ref: invalid reference name %q", name)
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("ref: invalid control character in reference name %q", name)
		}
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || strings.HasPrefix(part, ".") ||
			strings.HasSuffix(part, ".") || strings.HasSuffix(part, ".lock") {
			return fmt.Errorf("ref: invalid reference name %q", name)
		}
	}
	return nil
}

func (s *Store) refPath(refName string) (string, error) {
	if err := validateRefName(refName); err != nil {
		return "", err
	}
	rootInfo, err := os.Lstat(s.GitDir)
	if err != nil {
		return "", fmt.Errorf("ref: inspect repository metadata directory: %w", err)
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("ref: repository metadata path is not a real directory")
	}
	parts := strings.Split(refName, "/")
	parent := s.GitDir
	for _, component := range parts[:len(parts)-1] {
		parent = filepath.Join(parent, component)
		info, err := os.Lstat(parent)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("ref: inspect reference directory %s: %w", parent, err)
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("ref: refusing unsafe reference directory %s", parent)
		}
	}
	return filepath.Join(s.GitDir, filepath.FromSlash(refName)), nil
}

// ReadRef resolves a direct or symbolic reference to an object digest.
func (s *Store) ReadRef(refName string) (sha1.Digest, error) {
	return s.readRef(refName, make(map[string]bool), 0)
}

func (s *Store) readRef(refName string, seen map[string]bool, depth int) (sha1.Digest, error) {
	if depth > 8 {
		return sha1.Zero, fmt.Errorf("ref: symbolic reference depth exceeded at %s", refName)
	}
	path, err := s.refPath(refName)
	if err != nil {
		return sha1.Zero, err
	}
	if seen[refName] {
		return sha1.Zero, fmt.Errorf("ref: symbolic reference cycle at %s", refName)
	}
	seen[refName] = true

	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if strings.HasPrefix(refName, "refs/") {
				packed, packedErr := readPackedRefs(s.GitDir)
				if packedErr != nil {
					return sha1.Zero, packedErr
				}
				if id, ok := packed[refName]; ok {
					return id, nil
				}
			}
			return sha1.Zero, fmt.Errorf("%w: %s", ErrNotFound, refName)
		}
		return sha1.Zero, err
	}
	if !info.Mode().IsRegular() {
		return sha1.Zero, fmt.Errorf("ref: %s is not a regular file", refName)
	}
	b, err := readRegularRefFile(path)
	if err != nil {
		return sha1.Zero, err
	}
	txt := strings.TrimSpace(string(b))
	if strings.HasPrefix(txt, "ref: ") {
		target := strings.TrimPrefix(txt, "ref: ")
		if err := validateRefName(target); err != nil {
			return sha1.Zero, fmt.Errorf("ref: invalid symbolic target in %s: %w", refName, err)
		}
		return s.readRef(target, seen, depth+1)
	}
	d, err := sha1.FromHex(txt)
	if err != nil {
		return sha1.Zero, fmt.Errorf("ref: malformed %s", refName)
	}
	return d, nil
}

// acquireLock creates the Git-compatible <ref>.lock file exclusively.
func (s *Store) acquireLock(refName string) (string, *lockfile.Lock, error) {
	path, err := s.refPath(refName)
	if err != nil {
		return "", nil, err
	}
	lock, err := lockfile.Acquire(path, 0o644)
	if err != nil {
		if errors.Is(err, lockfile.ErrLocked) {
			return "", nil, fmt.Errorf("%w: %s", ErrLockExists, refName)
		}
		return "", nil, fmt.Errorf("ref: acquire lock for %s: %w", refName, err)
	}
	return path, lock, nil
}

// UpdateRef atomically updates a direct reference only when its current value
// matches expected. A nil expected value means the reference must not exist.
// Symbolic references are rejected; callers must update the resolved branch ref.
func (s *Store) UpdateRef(refName string, expected *sha1.Digest, next sha1.Digest) error {
	path, lock, err := s.acquireLock(refName)
	if err != nil {
		return err
	}
	defer lock.Close()

	var current *sha1.Digest
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("ref: %s is not a regular file", refName)
		}
		data, readErr := readRegularRefFile(path)
		if readErr != nil {
			return readErr
		}
		value := strings.TrimSpace(string(data))
		if strings.HasPrefix(value, "ref: ") {
			return fmt.Errorf("ref: compare-and-swap requires a direct reference: %s", refName)
		}
		digest, parseErr := sha1.FromHex(value)
		if parseErr != nil {
			return fmt.Errorf("ref: malformed %s", refName)
		}
		current = &digest
	} else if errors.Is(err, os.ErrNotExist) && strings.HasPrefix(refName, "refs/") {
		packed, packedErr := readPackedRefs(s.GitDir)
		if packedErr != nil {
			return packedErr
		}
		if digest, ok := packed[refName]; ok {
			current = &digest
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if (expected == nil) != (current == nil) ||
		(expected != nil && current != nil && *expected != *current) {
		return fmt.Errorf("%w: %s", ErrReferenceChanged, refName)
	}
	return lock.Commit([]byte(next.Hex() + "\n"))
}

// WriteRef atomically sets refName to digest (non-symbolic).
func (s *Store) WriteRef(refName string, d sha1.Digest) error {
	_, lock, err := s.acquireLock(refName)
	if err != nil {
		return err
	}
	defer lock.Close()
	return lock.Commit([]byte(d.Hex() + "\n"))
}

// WriteRefSymbolic atomically makes refName point to another ref.
func (s *Store) WriteRefSymbolic(refName, target string) error {
	if err := validateRefName(target); err != nil {
		return fmt.Errorf("ref: invalid symbolic target: %w", err)
	}
	_, lock, err := s.acquireLock(refName)
	if err != nil {
		return err
	}
	defer lock.Close()
	return lock.Commit([]byte("ref: " + target + "\n"))
}

// Head returns the digest HEAD points to, resolving symbolic refs.
func (s *Store) Head() (sha1.Digest, error) {
	return s.ReadRef("HEAD")
}

// SetHead sets HEAD to a digest or symbolic target.
func (s *Store) SetHead(target string) error {
	if strings.HasPrefix(target, "ref: ") {
		return s.WriteRefSymbolic("HEAD", strings.TrimPrefix(target, "ref: "))
	}
	d, err := sha1.FromHex(target)
	if err != nil {
		return err
	}
	return s.WriteRef("HEAD", d)
}

// ListRefs lists all refs under refs/heads and refs/tags.
func (s *Store) ListRefs() (map[string]sha1.Digest, error) {
	out := make(map[string]sha1.Digest)
	packed, err := readPackedRefs(s.GitDir)
	if err != nil {
		return nil, err
	}
	for name, id := range packed {
		if strings.HasPrefix(name, "refs/heads/") || strings.HasPrefix(name, "refs/tags/") {
			out[name] = id
		}
	}
	for _, ns := range []string{"refs/heads", "refs/tags"} {
		root := filepath.Join(s.GitDir, ns)
		if err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !info.Mode().IsRegular() {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(filepath.Join(ns, rel))
			d, err := s.ReadRef(name)
			if err != nil {
				return err
			}
			out[name] = d
			return nil
		}); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return out, nil
}

// ListAllRefs lists every regular reference under refs/, including remote-tracking
// refs and namespaces such as notes. Lock files and symlinks are not references.
func (s *Store) ListAllRefs() (map[string]sha1.Digest, error) {
	out, err := readPackedRefs(s.GitDir)
	if err != nil {
		return nil, err
	}
	root := filepath.Join(s.GitDir, "refs")
	err = filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".lock") {
			return nil
		}
		name := "refs/" + filepath.ToSlash(rel)
		id, err := s.ReadRef(name)
		if err != nil {
			return fmt.Errorf("ref: list %s: %w", name, err)
		}
		out[name] = id
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteRef removes a loose and/or packed ref while holding the relevant
// Git-style locks. The packed snapshot is rewritten before a loose override
// is removed, so a failed loose removal cannot resurrect the packed value.
func (s *Store) DeleteRef(refName string) error {
	path, lock, err := s.acquireLock(refName)
	if err != nil {
		return err
	}
	var looseExists bool
	defer func() {
		_ = lock.Close()
		if !looseExists {
			_ = s.removeEmptyRefDirs(refName)
		}
	}()

	info, statErr := os.Lstat(path)
	looseExists = statErr == nil
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return fmt.Errorf("ref: inspect %s: %w", refName, statErr)
	}
	if looseExists && !info.Mode().IsRegular() {
		return fmt.Errorf("ref: refusing to delete non-regular reference %s", refName)
	}

	packedExists, err := s.deletePackedRef(refName)
	if err != nil {
		return err
	}
	if !looseExists && !packedExists {
		return fmt.Errorf("%w: %s", ErrNotFound, refName)
	}
	if looseExists {
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("ref: delete %s: %w", refName, err)
		}
	}
	return nil
}

// deletePackedRef removes a name from packed-refs under packed-refs.lock.
// Rewriting without peeled metadata is valid: peeled lines are an optimization.
func (s *Store) deletePackedRef(refName string) (bool, error) {
	packedPath := filepath.Join(s.GitDir, "packed-refs")
	info, err := os.Lstat(packedPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("ref: inspect packed-refs: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return false, errors.New("ref: packed-refs is not a regular file")
	}
	packedLock, err := lockfile.Acquire(packedPath, 0o644)
	if err != nil {
		return false, fmt.Errorf("ref: lock packed-refs: %w", err)
	}
	defer packedLock.Close()

	refs, err := readPackedRefs(s.GitDir)
	if err != nil {
		return false, err
	}
	if _, exists := refs[refName]; !exists {
		return false, nil
	}
	delete(refs, refName)
	names := make([]string, 0, len(refs))
	for name := range refs {
		names = append(names, name)
	}
	sort.Strings(names)
	var output strings.Builder
	output.WriteString("# pack-refs with: sorted\n")
	for _, name := range names {
		output.WriteString(refs[name].Hex())
		output.WriteByte(' ')
		output.WriteString(name)
		output.WriteByte('\n')
	}
	if err := packedLock.Commit([]byte(output.String())); err != nil {
		return false, fmt.Errorf("ref: publish packed-refs: %w", err)
	}
	return true, nil
}

// removeEmptyRefDirs removes only empty directories created while locking a
// packed-only ref. It never removes the refs root or non-empty directories.
func (s *Store) removeEmptyRefDirs(refName string) error {
	if !strings.HasPrefix(refName, "refs/") {
		return nil
	}
	root := filepath.Join(s.GitDir, "refs")
	parent := filepath.Dir(filepath.Join(s.GitDir, filepath.FromSlash(refName)))
	for parent != root && parent != "." {
		if err := os.Remove(parent); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				parent = filepath.Dir(parent)
				continue
			}
			break
		}
		parent = filepath.Dir(parent)
	}
	return nil
}

// CurrentBranch returns the short branch name HEAD points to, or "" if detached.
func (s *Store) CurrentBranch() (string, error) {
	path, err := s.refPath("HEAD")
	if err != nil {
		return "", err
	}
	b, err := readRegularRefFile(path)
	if err != nil {
		return "", err
	}
	txt := strings.TrimSpace(string(b))
	if strings.HasPrefix(txt, "ref: refs/heads/") {
		return strings.TrimPrefix(txt, "ref: refs/heads/"), nil
	}
	return "", nil
}

func readRegularRefFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("ref: refusing non-regular reference file %s", path)
	}
	if info.Size() > 4096 {
		return nil, fmt.Errorf("ref: reference file %s exceeds 4 KiB safety limit", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
		return nil, fmt.Errorf("ref: reference file %s changed while opening", path)
	}
	data, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil {
		return nil, err
	}
	if len(data) > 4096 {
		return nil, fmt.Errorf("ref: reference file %s exceeds 4 KiB safety limit", path)
	}
	return data, nil
}
