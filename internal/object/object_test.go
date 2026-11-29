package object

import (
	"testing"
)

func TestDecompressWithLimitRejectsOversizedPayload(t *testing.T) {
	compressed, err := Compress(BlobType, []byte("payload larger than the test limit"))
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	if _, err := decompressWithLimit(compressed, 8); err == nil {
		t.Fatal("expected decompression limit error")
	}
}

func TestDecompressWithLimitAcceptsPayloadWithinLimit(t *testing.T) {
	want := []byte("small payload")
	compressed, err := Compress(BlobType, want)
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	raw, err := decompressWithLimit(compressed, 128)
	if err != nil {
		t.Fatalf("decompress: %v", err)
	}
	typ, got, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if typ != BlobType {
		t.Fatalf("type = %q, want %q", typ, BlobType)
	}
	if string(got) != string(want) {
		t.Fatalf("payload = %q, want %q", got, want)
	}
}

func TestDecompressWithLimitRejectsNegativeLimit(t *testing.T) {
	if _, err := decompressWithLimit(nil, -1); err == nil {
		t.Fatal("expected invalid limit error")
	}
}
