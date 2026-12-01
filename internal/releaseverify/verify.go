package releaseverify

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/tuf"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

const (
	maxManifestSize         = 1 << 20
	maxAttestationSize      = 8 << 20
	sigstoreOIDCIssuer      = "https://token.actions.githubusercontent.com"
	releaseWorkflowPath     = "https://github.com/SneppX/vstodo/.github/workflows/release.yml"
	slsaProvenancePredicate = "https://slsa.dev/provenance/v1"
)

// validReleaseTag enforces the SemVer 2.0 syntax used by release tags.
func validReleaseTag(tag string) bool {
	value := strings.TrimPrefix(tag, "v")
	if value == tag || value == "" {
		return false
	}
	if coreAndPrerelease, build, found := strings.Cut(value, "+"); found {
		if build == "" || strings.Contains(build, "+") || !validReleaseIdentifiers(build, false) {
			return false
		}
		value = coreAndPrerelease
	}
	core, prerelease, hasPrerelease := strings.Cut(value, "-")
	if hasPrerelease && !validReleaseIdentifiers(prerelease, true) {
		return false
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" || !releaseASCIIDigits(part) || (len(part) > 1 && part[0] == '0') {
			return false
		}
	}
	return true
}

func validReleaseIdentifiers(value string, prerelease bool) bool {
	for _, identifier := range strings.Split(value, ".") {
		if identifier == "" {
			return false
		}
		numeric := true
		for i := 0; i < len(identifier); i++ {
			c := identifier[i]
			if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '-') {
				return false
			}
			if c < '0' || c > '9' {
				numeric = false
			}
		}
		if prerelease && numeric && len(identifier) > 1 && identifier[0] == '0' {
			return false
		}
	}
	return true
}

func releaseASCIIDigits(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

// Verify checks that manifest is attested by the official VSTodo release workflow
// for the exact version tag. It verifies the Sigstore certificate, transparency
// log inclusion, certificate timestamp, artifact digest, and SLSA predicate type.
func Verify(ctx context.Context, tag string, manifest, attestation []byte) error {
	if ctx == nil {
		return errors.New("verification context is required")
	}
	if !validReleaseTag(tag) {
		return fmt.Errorf("invalid release tag %q", tag)
	}
	if len(manifest) == 0 || len(manifest) > maxManifestSize {
		return errors.New("release checksum manifest is empty or exceeds the size limit")
	}
	if len(attestation) == 0 || len(attestation) > maxAttestationSize {
		return errors.New("release attestation is empty or exceeds the size limit")
	}

	digest := sha256.Sum256(manifest)
	verifier, err := newVerifier(ctx)
	if err != nil {
		return fmt.Errorf("load Sigstore trust material: %w", err)
	}
	result, err := verifyBundle(verifier, attestation, "sha256", digest[:], releaseWorkflowIdentity(tag))
	if err != nil {
		return fmt.Errorf("verify signed release provenance: %w", err)
	}
	if result == nil || result.Statement == nil {
		return errors.New("release attestation does not contain an in-toto statement")
	}
	if result.Statement.PredicateType != slsaProvenancePredicate {
		return fmt.Errorf("unexpected release attestation predicate %q", result.Statement.PredicateType)
	}
	return nil
}

func releaseWorkflowIdentity(tag string) string {
	return "^" + regexp.QuoteMeta(releaseWorkflowPath) + "@refs/tags/" + regexp.QuoteMeta(tag) + "$"
}

func newVerifier(ctx context.Context) (*verify.Verifier, error) {
	options := tuf.DefaultOptions()
	options.Context = ctx
	client, err := tuf.New(options)
	if err != nil {
		return nil, fmt.Errorf("create Sigstore TUF client: %w", err)
	}
	trustedMaterial, err := root.GetTrustedRoot(client)
	if err != nil {
		return nil, fmt.Errorf("load Sigstore trusted root: %w", err)
	}
	verifier, err := verify.NewVerifier(
		trustedMaterial,
		verify.WithSignedCertificateTimestamps(1),
		verify.WithTransparencyLog(1),
		verify.WithObserverTimestamps(1),
	)
	if err != nil {
		return nil, fmt.Errorf("create Sigstore verifier: %w", err)
	}
	return verifier, nil
}

func verifyBundle(verifier *verify.Verifier, data []byte, algorithm string, digest []byte, identityPattern string) (*verify.VerificationResult, error) {
	file, err := os.CreateTemp("", "vstodo-sigstore-bundle-*.json")
	if err != nil {
		return nil, fmt.Errorf("create temporary attestation file: %w", err)
	}
	path := file.Name()
	defer os.Remove(path)
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("write temporary attestation file: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("close temporary attestation file: %w", err)
	}

	entity, err := bundle.LoadJSONFromPath(path)
	if err != nil {
		return nil, fmt.Errorf("parse Sigstore bundle: %w", err)
	}
	identity, err := verify.NewShortCertificateIdentity(sigstoreOIDCIssuer, "", "", identityPattern)
	if err != nil {
		return nil, fmt.Errorf("configure expected release identity: %w", err)
	}
	result, err := verifier.Verify(
		entity,
		verify.NewPolicy(
			verify.WithArtifactDigest(algorithm, digest),
			verify.WithCertificateIdentity(identity),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("Sigstore verification failed: %w", err)
	}
	return result, nil
}
