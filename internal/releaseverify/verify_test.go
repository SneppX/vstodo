package releaseverify

import (
	"context"
	"encoding/hex"
	"os"
	"testing"
)

func TestReleaseWorkflowIdentityIsTagScoped(t *testing.T) {
	got := releaseWorkflowIdentity("v1.2.3")
	want := "^https://github\\.com/SneppX/vstodo/\\.github/workflows/release\\.yml@refs/tags/v1\\.2\\.3$"
	if got != want {
		t.Fatalf("releaseWorkflowIdentity() = %q, want %q", got, want)
	}
}

func TestVerifyBundleFixture(t *testing.T) {
	if os.Getenv("VSTODO_TEST_SIGSTORE") != "1" {
		t.Skip("set VSTODO_TEST_SIGSTORE=1 to run the online Sigstore verification test")
	}
	data, err := os.ReadFile("testdata/bundle-provenance.json")
	if err != nil {
		t.Fatal(err)
	}
	digest, err := hex.DecodeString("76176ffa33808b54602c7c35de5c6e9a4deb96066dba6533f50ac234f4f1f4c6b3527515dc17c06fbe2860030f410eee69ea20079bd3a2c6f3dcf3b329b10751")
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := newVerifier(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	identity := "^https://github\\.com/sigstore/sigstore-js/\\.github/workflows/release\\.yml@refs/heads/main$"
	result, err := verifyBundle(verifier, data, "sha512", digest, identity)
	if err != nil {
		t.Fatalf("valid Sigstore fixture was rejected: %v", err)
	}
	if result.Statement == nil || result.Statement.PredicateType != "https://slsa.dev/provenance/v0.2" {
		t.Fatalf("unexpected fixture predicate: %#v", result.Statement)
	}

	wrongDigest := append([]byte(nil), digest...)
	wrongDigest[0] ^= 0xff
	if _, err := verifyBundle(verifier, data, "sha512", wrongDigest, identity); err == nil {
		t.Fatal("verification accepted an artifact with the wrong digest")
	}
	if _, err := verifyBundle(verifier, data, "sha512", digest, "^https://github\\.com/attacker/"); err == nil {
		t.Fatal("verification accepted an untrusted workflow identity")
	}
}

func TestVerifyRejectsInvalidReleaseTags(t *testing.T) {
	invalid := []string{
		"1.2.3", "vv1.2.3", "v01.2.3", "v1.02.3", "v1.2.03",
		"v1.2.3-", "v1.2.3-01", "v1.2.3-alpha..1", "v1.2.3+",
		"v1.2.3+build..2", "v1.2.3+build+other", "v1.2.3-α",
	}
	for _, tag := range invalid {
		if err := Verify(context.Background(), tag, []byte("manifest"), []byte("attestation")); err == nil {
			t.Errorf("Verify accepted invalid release tag %q", tag)
		}
	}
}

func TestValidReleaseTag(t *testing.T) {
	valid := []string{"v0.0.1", "v1.2.3-rc.1", "v1.2.3-alpha-beta+build.007"}
	for _, tag := range valid {
		if !validReleaseTag(tag) {
			t.Errorf("validReleaseTag(%q) = false", tag)
		}
	}
}
