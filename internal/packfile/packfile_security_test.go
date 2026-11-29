package packfile

import (
	"bytes"
	"compress/zlib"
	cryptosha1 "crypto/sha1"
	"encoding/binary"
	"testing"

	"vstodo/internal/object"
	"vstodo/internal/sha1"
)

func sealTestPack(body []byte) []byte {
	sum := cryptosha1.Sum(body)
	return append(append([]byte(nil), body...), sum[:]...)
}

func TestReadPackRejectsUntrustedObjectCountBeforeAllocation(t *testing.T) {
	body := make([]byte, 12)
	copy(body[:4], "PACK")
	binary.BigEndian.PutUint32(body[4:8], 2)
	binary.BigEndian.PutUint32(body[8:12], ^uint32(0))
	if _, err := ReadPack(sealTestPack(body)); err == nil {
		t.Fatal("ReadPack accepted an impossible object count")
	}
}

func TestReadPackRejectsDecompressionBeyondDeclaredSize(t *testing.T) {
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	if _, err := writer.Write(bytes.Repeat([]byte("x"), 1024)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 12)
	copy(body[:4], "PACK")
	binary.BigEndian.PutUint32(body[4:8], 2)
	binary.BigEndian.PutUint32(body[8:12], 1)
	body = append(body, objHeader(ObjBlob, 1)...)
	body = append(body, compressed.Bytes()...)
	if _, err := ReadPack(sealTestPack(body)); err == nil {
		t.Fatal("ReadPack accepted decompressed content larger than its declared size")
	}
}

func TestReadPackRejectsTrailingBytesAfterDeclaredObjects(t *testing.T) {
	payload := []byte("small payload")
	obj := &object.Object{Type: object.BlobType, Data: payload}
	valid, _, err := NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	body := append([]byte(nil), valid[:len(valid)-20]...)
	body = append(body, 0xff)
	if _, err := ReadPack(sealTestPack(body)); err == nil {
		t.Fatal("ReadPack accepted trailing bytes after its declared objects")
	}
}

func TestReadHeaderRejectsSizeOverflow(t *testing.T) {
	malformed := []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00}
	if _, _, _, err := readHeader(malformed, 0); err == nil {
		t.Fatal("readHeader accepted an overflowing object size")
	}
}

func TestPackWriterComputesMissingObjectID(t *testing.T) {
	obj := &object.Object{Type: object.BlobType, Data: []byte("content")}
	data, _, err := NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := ReadPack(data)
	if err != nil {
		t.Fatal(err)
	}
	want := object.ComputeID(object.BlobType, obj.Data)
	if len(pack.Objects) != 1 || pack.Objects[0].ID != want {
		t.Fatalf("pack object ID = %v, want %s", pack.Objects, want.Hex())
	}
}

func TestPackWriterRejectsIncorrectObjectIDAndVersion(t *testing.T) {
	obj := &object.Object{Type: object.BlobType, Data: []byte("content"), ID: sha1.Digest{1}}
	if _, _, err := NewPackWriter(obj).WritePack(); err == nil {
		t.Fatal("PackWriter accepted an incorrect object ID")
	}
	writer := NewPackWriter(&object.Object{Type: object.BlobType, Data: []byte("content")})
	writer.SetVersion(99)
	if _, _, err := writer.WritePack(); err == nil {
		t.Fatal("PackWriter accepted an unsupported version")
	}
}

func TestReadIndexRejectsFanoutThatDoesNotMatchIDs(t *testing.T) {
	obj := &object.Object{Type: object.BlobType, Data: []byte("fanout validation")}
	packBytes, _, err := NewPackWriter(obj).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := ReadPack(packBytes)
	if err != nil {
		t.Fatal(err)
	}
	indexBytes, err := WriteIndex(BuildIndexFromPack(pack))
	if err != nil {
		t.Fatal(err)
	}
	id := pack.Objects[0].ID
	if id[0] == 255 {
		t.Fatal("test object unexpectedly hashes into final fanout bucket")
	}
	for i := 0; i < 256; i++ {
		value := uint32(0)
		if i == 255 {
			value = 1
		}
		binary.BigEndian.PutUint32(indexBytes[8+i*4:12+i*4], value)
	}
	checksumOffset := len(indexBytes) - 20
	sum := cryptosha1.Sum(indexBytes[:checksumOffset])
	copy(indexBytes[checksumOffset:], sum[:])
	if _, err := ReadIndex(indexBytes); err == nil {
		t.Fatal("ReadIndex accepted a monotonic but inconsistent fan-out table")
	}
}

func TestReadPackResolvesRefDeltaWhoseBaseAppearsLater(t *testing.T) {
	baseData := bytes.Repeat([]byte("base-data-"), 64)
	targetData := append(append([]byte(nil), baseData...), []byte("-extended")...)
	baseID := object.ComputeID(object.BlobType, baseData)
	var deltaBuffer bytes.Buffer
	writeVarInt(&deltaBuffer, uint64(len(baseData)))
	writeVarInt(&deltaBuffer, uint64(len(targetData)))
	for offset := 0; offset < len(targetData); {
		chunkSize := len(targetData) - offset
		if chunkSize > 127 {
			chunkSize = 127
		}
		deltaBuffer.WriteByte(byte(chunkSize))
		deltaBuffer.Write(targetData[offset : offset+chunkSize])
		offset += chunkSize
	}
	delta := deltaBuffer.Bytes()
	compressedDelta, err := zlibCompress(delta)
	if err != nil {
		t.Fatal(err)
	}
	compressedBase, err := zlibCompress(baseData)
	if err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	body.WriteString("PACK")
	if err := binary.Write(&body, binary.BigEndian, uint32(2)); err != nil {
		t.Fatal(err)
	}
	if err := binary.Write(&body, binary.BigEndian, uint32(2)); err != nil {
		t.Fatal(err)
	}
	body.Write(objHeader(ObjREFDelta, uint64(len(delta))))
	body.Write(baseID[:])
	body.Write(compressedDelta)
	body.Write(objHeader(ObjBlob, uint64(len(baseData))))
	body.Write(compressedBase)

	pack, err := ReadPack(sealTestPack(body.Bytes()))
	if err != nil {
		t.Fatalf("ReadPack failed to resolve a forward REF_DELTA base: %v", err)
	}
	targetID := object.ComputeID(object.BlobType, targetData)
	got, ok := pack.Lookup(targetID)
	if !ok {
		t.Fatalf("resolved pack is missing target object %s", targetID.Hex())
	}
	if !bytes.Equal(got.Data, targetData) {
		t.Fatalf("resolved target = %q, want %q", got.Data, targetData)
	}
}

func TestReadPackResolvesOFSDeltaWhoseBaseIsAnUnresolvedRefDelta(t *testing.T) {
	baseData := []byte("root object")
	firstData := []byte("root object plus one")
	secondData := []byte("root object plus one and two")
	baseID := object.ComputeID(object.BlobType, baseData)

	makeInsertDelta := func(base, target []byte) []byte {
		var delta bytes.Buffer
		writeVarInt(&delta, uint64(len(base)))
		writeVarInt(&delta, uint64(len(target)))
		for offset := 0; offset < len(target); {
			chunkSize := len(target) - offset
			if chunkSize > 127 {
				chunkSize = 127
			}
			delta.WriteByte(byte(chunkSize))
			delta.Write(target[offset : offset+chunkSize])
			offset += chunkSize
		}
		return delta.Bytes()
	}
	firstDelta := makeInsertDelta(baseData, firstData)
	secondDelta := makeInsertDelta(firstData, secondData)
	firstCompressed, err := zlibCompress(firstDelta)
	if err != nil {
		t.Fatal(err)
	}
	secondCompressed, err := zlibCompress(secondDelta)
	if err != nil {
		t.Fatal(err)
	}
	baseCompressed, err := zlibCompress(baseData)
	if err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	body.WriteString("PACK")
	if err := binary.Write(&body, binary.BigEndian, uint32(2)); err != nil {
		t.Fatal(err)
	}
	if err := binary.Write(&body, binary.BigEndian, uint32(3)); err != nil {
		t.Fatal(err)
	}
	firstOffset := uint64(body.Len())
	body.Write(objHeader(ObjREFDelta, uint64(len(firstDelta))))
	body.Write(baseID[:])
	body.Write(firstCompressed)
	secondOffset := uint64(body.Len())
	body.Write(objHeader(ObjOFSDelta, uint64(len(secondDelta))))
	body.Write(encodeOFSOffset(secondOffset - firstOffset))
	body.Write(secondCompressed)
	body.Write(objHeader(ObjBlob, uint64(len(baseData))))
	body.Write(baseCompressed)

	pack, err := ReadPack(sealTestPack(body.Bytes()))
	if err != nil {
		t.Fatalf("ReadPack failed to resolve OFS_DELTA based on an unresolved REF_DELTA: %v", err)
	}
	targetID := object.ComputeID(object.BlobType, secondData)
	got, ok := pack.Lookup(targetID)
	if !ok {
		t.Fatalf("resolved pack is missing final delta object %s", targetID.Hex())
	}
	if !bytes.Equal(got.Data, secondData) {
		t.Fatalf("resolved final object = %q, want %q", got.Data, secondData)
	}
}

func TestPackWriterSkipsDeltaSearchForLargeObjects(t *testing.T) {
	base := bytes.Repeat([]byte("a"), maxPackDeltaSearchObjectSize+1)
	target := append([]byte(nil), base...)
	target[len(target)-1] = 'b'
	objects := []*object.Object{
		{Type: object.BlobType, Data: base},
		{Type: object.BlobType, Data: target},
	}
	packBytes, _, err := NewPackWriter(objects...).WritePack()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := ReadPack(packBytes)
	if err != nil {
		t.Fatal(err)
	}
	for _, packed := range pack.Objects {
		if ObjectType(packBytes[packed.Offset]>>4) == ObjOFSDelta {
			t.Fatal("PackWriter used delta search above the configured object-size limit")
		}
	}
}
