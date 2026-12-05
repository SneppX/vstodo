// Package tree builds and parses Git-compatible tree objects.
package tree

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"vstodo/internal/object"
	"vstodo/internal/sha1"
)

// Entry is one entry in a tree object.
type Entry struct {
	Mode string // 100644, 100755, 40000, 120000, or 160000
	Name string
	ID   sha1.Digest
}

// Tree is a decoded tree object.
type Tree struct {
	Entries []Entry
	raw     []byte
}

func isTreeMode(mode string) bool {
	return mode == "40000" || mode == "040000"
}

func canonicalMode(mode string) string {
	if mode == "040000" {
		return "40000"
	}
	return mode
}

func validMode(mode string) bool {
	switch mode {
	case "100644", "100755", "40000", "040000", "120000", "160000":
		return true
	default:
		return false
	}
}

// validName enforces portable tree components. Backslashes are rejected even
// on Unix so a repository cannot become path-traversable when checked out or
// used as a linked worktree on Windows.
func validName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		!strings.ContainsAny(name, "/\\\x00")
}

// entrySortKey implements Git's base-name ordering. A directory is compared
// as though its name had a trailing slash; a non-directory is compared as
// though its name had a trailing NUL byte.
func entrySortKey(entry Entry) []byte {
	key := []byte(entry.Name)
	if isTreeMode(entry.Mode) {
		return append(key, '/')
	}
	return append(key, 0)
}

// Parse decodes tree bytes. The id argument is retained for API compatibility.
// Legacy VSTodo trees using mode 040000 remain readable.
func Parse(_ sha1.Digest, data []byte) (*Tree, error) {
	t := &Tree{raw: append([]byte(nil), data...)}
	rest := data
	seen := make(map[string]struct{})
	for len(rest) > 0 {
		nul := bytes.IndexByte(rest, 0)
		if nul < 0 {
			return nil, fmt.Errorf("tree: malformed entry, missing NUL")
		}
		meta := rest[:nul]
		rest = rest[nul+1:]
		if len(rest) < sha1.Size {
			return nil, fmt.Errorf("tree: truncated object ID")
		}
		separator := bytes.IndexByte(meta, ' ')
		if separator <= 0 || separator == len(meta)-1 {
			return nil, fmt.Errorf("tree: malformed entry metadata %q", meta)
		}
		mode := string(meta[:separator])
		name := string(meta[separator+1:])
		if !validMode(mode) {
			return nil, fmt.Errorf("tree: unsupported mode %q", mode)
		}
		if !validName(name) {
			return nil, fmt.Errorf("tree: invalid entry name %q", name)
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("tree: duplicate entry name %q", name)
		}
		seen[name] = struct{}{}

		id, err := sha1.FromBytes(rest[:sha1.Size])
		if err != nil {
			return nil, fmt.Errorf("tree: invalid object ID: %w", err)
		}
		rest = rest[sha1.Size:]
		t.Entries = append(t.Entries, Entry{Mode: canonicalMode(mode), Name: name, ID: id})
	}
	return t, nil
}

// Marshal encodes entries in Git's canonical tree order and mode format.
func (t *Tree) Marshal() []byte {
	entries := make([]Entry, len(t.Entries))
	copy(entries, t.Entries)
	sort.Slice(entries, func(i, j int) bool {
		return bytes.Compare(entrySortKey(entries[i]), entrySortKey(entries[j])) < 0
	})

	var buf bytes.Buffer
	for _, entry := range entries {
		buf.WriteString(canonicalMode(entry.Mode))
		buf.WriteByte(' ')
		buf.WriteString(entry.Name)
		buf.WriteByte(0)
		buf.Write(entry.ID.Bytes())
	}
	return buf.Bytes()
}

// ID returns the content-addressed digest.
func (t *Tree) ID() sha1.Digest { return object.HashTree(t.Marshal()) }

// Build constructs a tree from entries.
func Build(entries []Entry) []byte {
	return (&Tree{Entries: entries}).Marshal()
}
