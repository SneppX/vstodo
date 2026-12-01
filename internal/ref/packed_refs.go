package ref

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"vstodo/internal/sha1"
)

const maxPackedRefsSize int64 = 64 << 20

// readPackedRefs reads Git's packed-refs snapshot without following symlinks.
func readPackedRefs(gitDir string) (map[string]sha1.Digest, error) {
	path := filepath.Join(gitDir, "packed-refs")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]sha1.Digest{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ref: inspect packed-refs: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("ref: packed-refs is not a regular file")
	}
	if info.Size() > maxPackedRefsSize {
		return nil, fmt.Errorf("ref: packed-refs exceeds %d-byte safety limit", maxPackedRefsSize)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ref: open packed-refs: %w", err)
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("ref: stat packed-refs: %w", err)
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, errors.New("ref: packed-refs changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxPackedRefsSize+1))
	if err != nil {
		return nil, fmt.Errorf("ref: read packed-refs: %w", err)
	}
	if int64(len(data)) > maxPackedRefsSize {
		return nil, fmt.Errorf("ref: packed-refs exceeds %d-byte safety limit", maxPackedRefsSize)
	}
	return parsePackedRefs(data)
}

// parsePackedRefs parses direct refs and validates peeled-tag records. Peeled
// records are metadata for the preceding tag and are not independent refs.
func parsePackedRefs(data []byte) (map[string]sha1.Digest, error) {
	refs := make(map[string]sha1.Digest)
	var previous string
	for lineNumber, line := range bytes.Split(data, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		if line[0] == '#' {
			continue
		}
		if line[0] == '^' {
			if previous == "" {
				return nil, fmt.Errorf("ref: packed-refs line %d has an orphan peeled object ID", lineNumber+1)
			}
			if !strings.HasPrefix(previous, "refs/tags/") {
				return nil, fmt.Errorf("ref: packed-refs line %d peels a non-tag reference %q", lineNumber+1, previous)
			}
			if _, err := sha1.FromHex(string(line[1:])); err != nil {
				return nil, fmt.Errorf("ref: packed-refs line %d has an invalid peeled object ID: %w", lineNumber+1, err)
			}
			previous = ""
			continue
		}
		if len(line) < 42 || line[40] != ' ' {
			return nil, fmt.Errorf("ref: malformed packed-refs line %d", lineNumber+1)
		}
		id, err := sha1.FromHex(string(line[:40]))
		if err != nil {
			return nil, fmt.Errorf("ref: invalid packed object ID on line %d: %w", lineNumber+1, err)
		}
		name := string(line[41:])
		if !strings.HasPrefix(name, "refs/") {
			return nil, fmt.Errorf("ref: invalid packed reference name %q", name)
		}
		if err := validateRefName(name); err != nil {
			return nil, fmt.Errorf("ref: invalid packed reference name %q: %w", name, err)
		}
		if _, exists := refs[name]; exists {
			return nil, fmt.Errorf("ref: duplicate packed reference %q", name)
		}
		refs[name] = id
		previous = name
	}
	return refs, nil
}
