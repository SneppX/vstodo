package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"vstodo/internal/releaseverify"
)

const (
	vstodoReleaseAPI = "https://api.github.com/repos/SneppX/vstodo/releases/latest"
	vstodoMaxAsset   = 512 << 20
)

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	TagName    string         `json:"tag_name"`
	HTMLURL    string         `json:"html_url"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []releaseAsset `json:"assets"`
}

func cmdUpdate(args []string) error {
	checkOnly, err := parseUpdateOptions(args)
	if err != nil {
		return err
	}
	current := strings.TrimPrefix(Version, "v")
	if current == "" || current == "dev" {
		return errors.New("updates are available only in official release builds")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	release, err := fetchLatestVSTodoRelease(ctx)
	if err != nil {
		return err
	}
	comparison, err := compareReleaseVersions(current, release.TagName)
	if err != nil {
		return err
	}
	if comparison >= 0 {
		fmt.Printf("VSTodo %s is up to date. Latest stable release: %s.\n", current, release.TagName)
		return nil
	}
	fmt.Printf("Update available: VSTodo %s -> %s\n", current, release.TagName)
	if checkOnly {
		if _, err := verifyVSTodoReleaseMetadata(ctx, release); err != nil {
			return fmt.Errorf("release provenance verification failed: %w", err)
		}
		fmt.Println("Signed release provenance verified.")
		fmt.Printf("Release notes and downloads: %s\n", release.HTMLURL)
		return nil
	}
	assetName, method, err := selectVSTodoUpdateAsset(release.TagName)
	if err != nil {
		fmt.Printf("Automatic installation is not supported for this installation: %v\n", err)
		fmt.Printf("Download the official installer here: %s\n", release.HTMLURL)
		return nil
	}
	downloaded, err := downloadVerifiedVSTodoAsset(ctx, release, assetName)
	if err != nil {
		return err
	}
	fmt.Printf("Verified signed release provenance and SHA-256 for %s.\n", assetName)
	if err := launchVSTodoUpdate(downloaded, method); err != nil {
		return err
	}
	if method == "deb" || method == "rpm" || method == "pacman" {
		_ = os.Remove(downloaded)
		_ = os.Remove(filepath.Dir(downloaded))
	} else {
		fmt.Printf("Installer launched. Temporary file: %s\n", downloaded)
	}
	return nil
}

func parseUpdateOptions(args []string) (bool, error) {
	checkOnly := false
	for _, arg := range args {
		if arg != "--check" {
			return false, errors.New("usage: vstodo --update [--check]")
		}
		checkOnly = true
	}
	return checkOnly, nil
}

func fetchLatestVSTodoRelease(ctx context.Context) (githubRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, vstodoReleaseAPI, nil)
	if err != nil {
		return githubRelease{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "VSTodo-Updater")
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, fmt.Errorf("query GitHub Releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("GitHub Releases returned HTTP %d", resp.StatusCode)
	}
	var release githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&release); err != nil {
		return githubRelease{}, fmt.Errorf("decode GitHub release metadata: %w", err)
	}
	if release.Draft || release.Prerelease || release.TagName == "" || release.HTMLURL == "" {
		return githubRelease{}, errors.New("GitHub did not return a published stable VSTodo release")
	}
	if _, err := compareReleaseVersions("0.0.0", release.TagName); err != nil {
		return githubRelease{}, fmt.Errorf("invalid GitHub release tag: %w", err)
	}
	return release, nil
}

type releaseVersion struct {
	core       [3]string
	prerelease []string
}

func parseReleaseVersion(value string) (releaseVersion, error) {
	var parsed releaseVersion
	if strings.HasPrefix(value, "v") {
		value = value[1:]
	}
	if value == "" || strings.TrimSpace(value) != value {
		return parsed, errors.New("invalid semantic version")
	}

	if before, build, found := strings.Cut(value, "+"); found {
		if build == "" || strings.Contains(build, "+") || !validVersionIdentifiers(build, false) {
			return parsed, errors.New("invalid build metadata")
		}
		value = before
	}
	core, prerelease, hasPrerelease := strings.Cut(value, "-")
	if hasPrerelease {
		if prerelease == "" || !validVersionIdentifiers(prerelease, true) {
			return parsed, errors.New("invalid prerelease identifier")
		}
		parsed.prerelease = strings.Split(prerelease, ".")
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return parsed, errors.New("expected semantic version X.Y.Z")
	}
	for i, part := range parts {
		if part == "" || !allASCIIDigits(part) || (len(part) > 1 && part[0] == '0') {
			return parsed, errors.New("invalid semantic version component")
		}
		parsed.core[i] = part
	}
	return parsed, nil
}

func validVersionIdentifiers(value string, prerelease bool) bool {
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

func allASCIIDigits(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func compareNumericIdentifiers(a, b string) int {
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return strings.Compare(a, b)
}

func compareReleaseVersions(current, latest string) (int, error) {
	a, err := parseReleaseVersion(current)
	if err != nil {
		return 0, fmt.Errorf("invalid current version: %w", err)
	}
	b, err := parseReleaseVersion(latest)
	if err != nil {
		return 0, fmt.Errorf("invalid latest version: %w", err)
	}
	for i := range a.core {
		if comparison := compareNumericIdentifiers(a.core[i], b.core[i]); comparison != 0 {
			return comparison, nil
		}
	}
	if len(a.prerelease) == 0 && len(b.prerelease) == 0 {
		return 0, nil
	}
	if len(a.prerelease) == 0 {
		return 1, nil
	}
	if len(b.prerelease) == 0 {
		return -1, nil
	}
	limit := len(a.prerelease)
	if len(b.prerelease) < limit {
		limit = len(b.prerelease)
	}
	for i := 0; i < limit; i++ {
		left, right := a.prerelease[i], b.prerelease[i]
		leftNumeric, rightNumeric := allASCIIDigits(left), allASCIIDigits(right)
		switch {
		case leftNumeric && rightNumeric:
			if comparison := compareNumericIdentifiers(left, right); comparison != 0 {
				return comparison, nil
			}
		case leftNumeric:
			return -1, nil
		case rightNumeric:
			return 1, nil
		default:
			if comparison := strings.Compare(left, right); comparison != 0 {
				return comparison, nil
			}
		}
	}
	if len(a.prerelease) < len(b.prerelease) {
		return -1, nil
	}
	if len(a.prerelease) > len(b.prerelease) {
		return 1, nil
	}
	return 0, nil
}

func selectVSTodoUpdateAsset(tag string) (string, string, error) {
	version := strings.TrimPrefix(tag, "v")
	executable, _ := os.Executable()
	executable, _ = filepath.EvalSymlinks(executable)
	arch := runtime.GOARCH
	switch runtime.GOOS {
	case "windows":
		directory := filepath.Dir(executable)
		if _, err := os.Stat(filepath.Join(directory, "unins000.exe")); err == nil {
			return fmt.Sprintf("vstodo-setup-%s-windows-%s.exe", version, arch), "inno", nil
		}
		if strings.Contains(strings.ToLower(executable), "program files") {
			return fmt.Sprintf("vstodo-%s-windows-%s.msi", version, arch), "msi", nil
		}
		return "", "", errors.New("use the official Windows installer for this installation")
	case "darwin":
		return fmt.Sprintf("vstodo-%s-macos-%s.pkg", version, arch), "pkg", nil
	case "linux":
		if !strings.HasPrefix(executable, "/usr/bin/") && !strings.HasPrefix(executable, "/usr/local/bin/") {
			return "", "", errors.New("this does not appear to be a system package installation")
		}
		if _, err := exec.LookPath("dpkg"); err == nil {
			return fmt.Sprintf("vstodo_%s_linux_%s.deb", version, arch), "deb", nil
		}
		if _, err := exec.LookPath("rpm"); err == nil {
			return fmt.Sprintf("vstodo_%s_linux_%s.rpm", version, arch), "rpm", nil
		}
		if _, err := exec.LookPath("pacman"); err == nil {
			return fmt.Sprintf("vstodo_%s_linux_%s.pkg.tar.zst", version, arch), "pacman", nil
		}
		return "", "", errors.New("no supported Linux package manager was detected")
	default:
		return "", "", fmt.Errorf("automatic updates are not yet supported on %s", runtime.GOOS)
	}
}

func newVSTodoReleaseHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 6 {
				return errors.New("release download exceeded redirect limit")
			}
			return validateVSTodoDownloadURL(req.URL.String())
		},
	}
}

func findVSTodoReleaseAssetURL(release githubRelease, name string) (string, error) {
	for _, asset := range release.Assets {
		if asset.Name != name {
			continue
		}
		if err := validateVSTodoDownloadURL(asset.BrowserDownloadURL); err != nil {
			return "", err
		}
		return asset.BrowserDownloadURL, nil
	}
	return "", fmt.Errorf("release %s does not contain %s", release.TagName, name)
}

func downloadVSTodoReleaseAsset(ctx context.Context, client *http.Client, release githubRelease, name string, maxSize int64) ([]byte, error) {
	assetURL, err := findVSTodoReleaseAssetURL(release, name)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "VSTodo-Updater")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download release asset %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("release asset %s returned HTTP %d", name, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, fmt.Errorf("read release asset %s: %w", name, err)
	}
	if len(data) == 0 || int64(len(data)) > maxSize {
		return nil, fmt.Errorf("release asset %s is empty or exceeds the size limit", name)
	}
	return data, nil
}

func verifyVSTodoReleaseMetadata(ctx context.Context, release githubRelease) ([]byte, error) {
	client := newVSTodoReleaseHTTPClient()
	manifest, err := downloadVSTodoReleaseAsset(ctx, client, release, "checksums.txt", 1<<20)
	if err != nil {
		return nil, fmt.Errorf("download release checksum manifest: %w", err)
	}
	attestation, err := downloadVSTodoReleaseAsset(ctx, client, release, "attestation.sigstore.json", 8<<20)
	if err != nil {
		return nil, fmt.Errorf("download signed release provenance: %w", err)
	}
	if err := releaseverify.Verify(ctx, release.TagName, manifest, attestation); err != nil {
		return nil, err
	}
	return manifest, nil
}

func downloadVerifiedVSTodoAsset(ctx context.Context, release githubRelease, assetName string) (string, error) {
	assetURL, err := findVSTodoReleaseAssetURL(release, assetName)
	if err != nil {
		return "", err
	}
	manifestBytes, err := verifyVSTodoReleaseMetadata(ctx, release)
	if err != nil {
		return "", fmt.Errorf("release provenance verification failed: %w", err)
	}
	expected, err := checksumForVSTodoAsset(string(manifestBytes), assetName)
	if err != nil {
		return "", err
	}
	client := newVSTodoReleaseHTTPClient()
	assetReq, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return "", err
	}
	assetReq.Header.Set("User-Agent", "VSTodo-Updater")
	assetResp, err := client.Do(assetReq)
	if err != nil {
		return "", fmt.Errorf("download release asset: %w", err)
	}
	defer assetResp.Body.Close()
	if assetResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("release asset returned HTTP %d", assetResp.StatusCode)
	}
	dir, err := os.MkdirTemp("", "vstodo-update-*")
	if err != nil {
		return "", err
	}
	destination := filepath.Join(dir, filepath.Base(assetName))
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	hash := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(assetResp.Body, vstodoMaxAsset+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.RemoveAll(dir)
		if copyErr != nil {
			return "", copyErr
		}
		return "", closeErr
	}
	if size == 0 || size > vstodoMaxAsset || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), expected) {
		_ = os.RemoveAll(dir)
		return "", errors.New("release asset failed its SHA-256 or size verification")
	}
	return destination, nil
}

func checksumForVSTodoAsset(manifest, assetName string) (string, error) {
	for _, line := range strings.Split(manifest, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.TrimPrefix(fields[1], "*") != assetName {
			continue
		}
		if len(fields[0]) != 64 {
			return "", errors.New("invalid SHA-256 entry in checksums.txt")
		}
		if _, err := hex.DecodeString(fields[0]); err != nil {
			return "", errors.New("invalid SHA-256 entry in checksums.txt")
		}
		return strings.ToLower(fields[0]), nil
	}
	return "", fmt.Errorf("checksums.txt does not contain %s", assetName)
}

func validateVSTodoDownloadURL(address string) error {
	parsed, err := url.Parse(address)
	if err != nil {
		return err
	}
	host := strings.ToLower(parsed.Hostname())
	if parsed.Scheme != "https" || parsed.User != nil ||
		(parsed.Port() != "" && parsed.Port() != "443") {
		return fmt.Errorf("refusing untrusted release URL %q", parsed.Host)
	}
	switch host {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return nil
	default:
		return fmt.Errorf("refusing untrusted release URL %q", parsed.Host)
	}
}

func launchVSTodoUpdate(path, method string) error {
	var command *exec.Cmd
	switch method {
	case "inno":
		command = exec.Command(path, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART")
	case "msi":
		command = exec.Command("msiexec.exe", "/i", path, "/passive", "/norestart")
	case "pkg":
		command = exec.Command("open", path)
	case "deb":
		return runVSTodoPackageInstaller("dpkg", "-i", path)
	case "rpm":
		return runVSTodoPackageInstaller("rpm", "-Uvh", path)
	case "pacman":
		return runVSTodoPackageInstaller("pacman", "-U", path)
	default:
		return fmt.Errorf("unsupported installer type %q", method)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("launch VSTodo update installer: %w", err)
	}
	fmt.Println("The VSTodo installer has started. Follow its prompts to finish the update.")
	return nil
}

func runVSTodoPackageInstaller(program string, args ...string) error {
	if os.Geteuid() != 0 {
		sudo, err := exec.LookPath("sudo")
		if err != nil {
			return errors.New("sudo is required to install this package; install it manually from the release page")
		}
		args = append([]string{program}, args...)
		program = sudo
	}
	command := exec.Command(program, args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}
