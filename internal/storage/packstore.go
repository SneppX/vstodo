// Package storage provides durable loose and pack-backed object storage.
package storage

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"vstodo/internal/object"
	"vstodo/internal/packfile"
	"vstodo/internal/sha1"
)

const (
	maxCachedPackBytes uint64 = 64 << 20
	maxPackFileBytes   int64  = 1 << 30
	maxPackIndexBytes  int64  = 64 << 20
)

// PackStore keeps newly written objects loose and stores received packs
// immutably under objects/pack. Pack files are published before their indexes;
// an incomplete pair is therefore ignored by readers.
type PackStore struct {
	Loose      *LooseStore
	ObjectsDir string
	PacksDir   string

	mu            sync.Mutex
	cache         map[string]*packfile.Pack
	indexCache    map[string]*packfile.PackIndex
	maxCacheBytes uint64
}

// NewPackStore creates a pack-aware store around an existing loose store.
func NewPackStore(loose *LooseStore, packsDir string) *PackStore {
	return &PackStore{Loose: loose, ObjectsDir: loose.ObjectsDir, PacksDir: packsDir, cache: make(map[string]*packfile.Pack), indexCache: make(map[string]*packfile.PackIndex), maxCacheBytes: maxCachedPackBytes}
}

// Store preserves the normal append-only loose-object write path.
func (s *PackStore) Store(obj *object.Object) (sha1.Digest, error) {
	if s == nil || s.Loose == nil {
		return sha1.Zero, errors.New("storage: pack store has no loose store")
	}
	return s.Loose.Store(obj)
}

// WriteRaw stores raw object payload as a loose object.
func (s *PackStore) WriteRaw(typ object.Type, data []byte) (sha1.Digest, error) {
	if s == nil || s.Loose == nil {
		return sha1.Zero, errors.New("storage: pack store has no loose store")
	}
	return s.Loose.WriteRaw(typ, data)
}

// Objects enumerates loose objects. Packed objects are intentionally excluded
// so loose-only garbage collection never mistakes immutable packs for loose files.
func (s *PackStore) Objects() ([]sha1.Digest, error) {
	if s == nil || s.Loose == nil {
		return nil, errors.New("storage: pack store has no loose store")
	}
	return s.Loose.Objects()
}

// AllObjects enumerates loose and indexed packed objects in stable order.
func (s *PackStore) AllObjects() ([]sha1.Digest, error) {
	ids, err := s.Objects()
	if err != nil {
		return nil, err
	}
	seen := make(map[sha1.Digest]struct{}, len(ids))
	for _, id := range ids {
		seen[id] = struct{}{}
	}
	if err := ensureRealDirectory(s.PacksDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ids, nil
		}
		return nil, fmt.Errorf("storage: unsafe pack directory: %w", err)
	}
	entries, err := os.ReadDir(s.PacksDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("storage: enumerate pack indexes: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".idx") {
			continue
		}
		indexPath := filepath.Join(s.PacksDir, entry.Name())
		idx, err := s.loadPackIndex(indexPath)
		if err != nil {
			return nil, err
		}
		for _, id := range idx.IDs {
			seen[id] = struct{}{}
		}
	}
	out := make([]sha1.Digest, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hex() < out[j].Hex() })
	return out, nil
}

// ReadRaw returns the compressed object representation, whether the object
// is loose or packed.
func (s *PackStore) ReadRaw(id sha1.Digest) ([]byte, error) {
	if s == nil || s.Loose == nil {
		return nil, errors.New("storage: pack store has no loose store")
	}
	raw, err := s.Loose.ReadRaw(id)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return raw, err
	}
	obj, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	return object.Compress(obj.Type, obj.Data)
}

// StoreRaw validates and stores a compressed object in the loose store.
func (s *PackStore) StoreRaw(id sha1.Digest, raw []byte) error {
	if s == nil || s.Loose == nil {
		return errors.New("storage: pack store has no loose store")
	}
	return s.Loose.StoreRaw(id, raw)
}

// StorePack validates and durably publishes a Git pack and its v2 index.
// The checksum-derived filename makes pack publication idempotent.
func (s *PackStore) StorePack(data []byte) (int, error) {
	if s == nil || s.Loose == nil {
		return 0, errors.New("storage: pack store has no loose store")
	}
	if int64(len(data)) > maxPackFileBytes {
		return 0, fmt.Errorf("storage: pack exceeds %d-byte safety limit", maxPackFileBytes)
	}
	pack, err := packfile.ReadPack(data)
	if err != nil {
		return 0, fmt.Errorf("storage: validate pack: %w", err)
	}
	idxBytes, err := packfile.WriteIndex(packfile.BuildIndexFromPack(pack))
	if err != nil {
		return 0, fmt.Errorf("storage: build pack index: %w", err)
	}
	if err := os.MkdirAll(s.ObjectsDir, 0o755); err != nil {
		return 0, fmt.Errorf("storage: create object directory: %w", err)
	}
	if err := ensureRealDirectory(s.ObjectsDir); err != nil {
		return 0, fmt.Errorf("storage: unsafe object directory: %w", err)
	}
	if err := os.MkdirAll(s.PacksDir, 0o755); err != nil {
		return 0, fmt.Errorf("storage: create pack directory: %w", err)
	}
	if err := ensureRealDirectory(s.PacksDir); err != nil {
		return 0, fmt.Errorf("storage: unsafe pack directory: %w", err)
	}
	stem := "pack-" + pack.Checksum.Hex()
	packPath := filepath.Join(s.PacksDir, stem+".pack")
	idxPath := filepath.Join(s.PacksDir, stem+".idx")
	if err := publishImmutable(packPath, data); err != nil {
		return 0, fmt.Errorf("storage: publish pack: %w", err)
	}
	if err := publishImmutable(idxPath, idxBytes); err != nil {
		return 0, fmt.Errorf("storage: publish pack index: %w", err)
	}
	s.mu.Lock()
	delete(s.cache, packPath)
	s.mu.Unlock()
	return len(pack.Objects), nil
}

// Load reads an object from loose storage first, then from an indexed pack.
func (s *PackStore) Load(id sha1.Digest) (*object.Object, error) {
	if s == nil || s.Loose == nil {
		return nil, errors.New("storage: pack store has no loose store")
	}
	obj, err := s.Loose.Load(id)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return obj, err
	}
	pack, err := s.findPack(id)
	if err != nil {
		return nil, err
	}
	if pack == nil {
		return nil, os.ErrNotExist
	}
	packed, ok := pack.Lookup(id)
	if !ok {
		return nil, os.ErrNotExist
	}
	return &object.Object{Type: packed.Type, Data: append([]byte(nil), packed.Data...), ID: id}, nil
}

// Has checks loose storage and then pack indexes without decoding pack contents.
func (s *PackStore) Has(id sha1.Digest) (bool, error) {
	if s == nil || s.Loose == nil {
		return false, errors.New("storage: pack store has no loose store")
	}
	ok, err := s.Loose.Has(id)
	if err != nil || ok {
		return ok, err
	}
	path, _, err := s.findPackIndex(id)
	return path != "", err
}

func (s *PackStore) findPack(id sha1.Digest) (*packfile.Pack, error) {
	idxPath, idx, err := s.findPackIndex(id)
	if err != nil || idxPath == "" {
		return nil, err
	}
	packPath := strings.TrimSuffix(idxPath, ".idx") + ".pack"
	s.mu.Lock()
	if cached := s.cache[packPath]; cached != nil {
		s.mu.Unlock()
		return cached, nil
	}
	s.mu.Unlock()
	if err := ensureRealDirectory(s.PacksDir); err != nil {
		return nil, fmt.Errorf("storage: unsafe pack directory: %w", err)
	}
	data, err := readRegularFile(packPath, maxPackFileBytes)
	if err != nil {
		return nil, fmt.Errorf("storage: read indexed pack %s: %w", packPath, err)
	}
	pack, err := packfile.ReadPack(data)
	if err != nil {
		return nil, fmt.Errorf("storage: decode indexed pack %s: %w", packPath, err)
	}
	if pack.Checksum != idx.PackChecksum {
		return nil, fmt.Errorf("storage: pack checksum does not match index %s", idxPath)
	}
	packed, ok := pack.Lookup(id)
	if !ok {
		return nil, fmt.Errorf("storage: index %s references an object missing from its pack", idxPath)
	}
	indexOffset, indexCRC, ok := idx.FindEntry(id)
	if !ok || indexOffset != packed.Offset || indexCRC != packed.CRC32 {
		return nil, fmt.Errorf("storage: pack index entry for %s does not match its pack", id.Hex())
	}
	var decodedSize uint64
	for _, packed := range pack.Objects {
		size := uint64(len(packed.Data))
		if size > s.maxCacheBytes-decodedSize {
			decodedSize = s.maxCacheBytes + 1
			break
		}
		decodedSize += size
	}
	if decodedSize <= s.maxCacheBytes {
		s.mu.Lock()
		if existing := s.cache[packPath]; existing != nil {
			pack = existing
		} else {
			// Keep at most one decoded pack. Large packs are decoded on demand
			// but never retained, bounding long-lived cache memory.
			for key := range s.cache {
				delete(s.cache, key)
			}
			s.cache[packPath] = pack
		}
		s.mu.Unlock()
	}
	return pack, nil
}

// loadPackIndex returns a parsed immutable index, caching successful reads.
func (s *PackStore) loadPackIndex(path string) (*packfile.PackIndex, error) {
	s.mu.Lock()
	if idx := s.indexCache[path]; idx != nil {
		s.mu.Unlock()
		return idx, nil
	}
	s.mu.Unlock()

	if err := ensureRealDirectory(s.PacksDir); err != nil {
		return nil, fmt.Errorf("storage: unsafe pack directory: %w", err)
	}
	data, err := readRegularFile(path, maxPackIndexBytes)
	if err != nil {
		return nil, fmt.Errorf("storage: read pack index %s: %w", path, err)
	}
	idx, err := packfile.ReadIndex(data)
	if err != nil {
		return nil, fmt.Errorf("storage: invalid pack index %s: %w", path, err)
	}
	packPath := strings.TrimSuffix(path, ".idx") + ".pack"
	packInfo, err := os.Lstat(packPath)
	if err != nil {
		return nil, fmt.Errorf("storage: pack index %s has no matching pack: %w", path, err)
	}
	if !packInfo.Mode().IsRegular() || packInfo.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("storage: matching pack for %s is not a regular file", path)
	}
	if packInfo.Size() > maxPackFileBytes {
		return nil, fmt.Errorf("storage: matching pack for %s exceeds %d-byte safety limit", path, maxPackFileBytes)
	}

	s.mu.Lock()
	if existing := s.indexCache[path]; existing != nil {
		idx = existing
	} else {
		s.indexCache[path] = idx
	}
	s.mu.Unlock()
	return idx, nil
}

func (s *PackStore) findPackIndex(id sha1.Digest) (string, *packfile.PackIndex, error) {
	if err := ensureRealDirectory(s.PacksDir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil, nil
		}
		return "", nil, fmt.Errorf("storage: unsafe pack directory: %w", err)
	}
	entries, err := os.ReadDir(s.PacksDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil, nil
		}
		return "", nil, fmt.Errorf("storage: enumerate pack indexes: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".idx") {
			continue
		}
		path := filepath.Join(s.PacksDir, entry.Name())
		idx, err := s.loadPackIndex(path)
		if err != nil {
			return "", nil, err
		}
		if _, ok := idx.Find(id); ok {
			return path, idx, nil
		}
	}
	return "", nil, nil
}

// publishImmutable writes a file using a synced temporary and atomic hard link.
// Existing content-addressed files are accepted only when their bytes match.
func publishImmutable(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".vstodo-pack-*")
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
	if err := tmp.Chmod(0o444); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Link(tmpPath, path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrExist) {
		return err
	}
	existing, err := readRegularFile(path, int64(len(data)))
	if err != nil {
		return err
	}
	if !bytes.Equal(existing, data) {
		return fmt.Errorf("storage: immutable file collision at %s", path)
	}
	return nil
}
