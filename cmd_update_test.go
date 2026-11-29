package main

import "testing"

func TestParseUpdateOptions(t *testing.T) {
	checkOnly, err := parseUpdateOptions([]string{"--check"})
	if err != nil || !checkOnly {
		t.Fatalf("parseUpdateOptions(--check) = %v, %v", checkOnly, err)
	}
	checkOnly, err = parseUpdateOptions(nil)
	if err != nil || checkOnly {
		t.Fatalf("parseUpdateOptions() = %v, %v", checkOnly, err)
	}
	if _, err := parseUpdateOptions([]string{"--force"}); err == nil {
		t.Fatal("parseUpdateOptions accepted an unknown option")
	}
}

func TestCompareReleaseVersions(t *testing.T) {
	tests := []struct {
		current string
		latest  string
		want    int
	}{
		{"0.2.0", "0.2.1", -1},
		{"v0.2.1", "0.2.1", 0},
		{"0.3.0", "0.2.1", 1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"1.0.0", "1.0.0-rc.1", 1},
		{"1.0.0-rc.2", "1.0.0-rc.10", -1},
		{"1.0.0-alpha.10", "1.0.0-alpha.2", 1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"1.0.0-beta", "1.0.0-beta.2", -1},
		{"1.0.0-beta.2", "1.0.0-beta.11", -1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"1.0.0+build.1", "1.0.0+build.2", 0},
		{"1.0.0-rc.999999999999999999999999", "1.0.0-rc.1000000000000000000000000", -1},
	}
	for _, test := range tests {
		got, err := compareReleaseVersions(test.current, test.latest)
		if err != nil {
			t.Fatalf("compareReleaseVersions(%q, %q): %v", test.current, test.latest, err)
		}
		if got != test.want {
			t.Errorf("compareReleaseVersions(%q, %q) = %d, want %d", test.current, test.latest, got, test.want)
		}
	}
}

func TestCompareReleaseVersionsRejectsInvalidVersions(t *testing.T) {
	invalid := []string{
		"1.2", "1.2.3.4", "01.2.3", "1.02.3", "1.2.03",
		"1.2.3-", "1.2.3-01", "1.2.3-alpha..1", "1.2.3+",
		"1.2.3+build..2", "1.2.3+build+other", " 1.2.3", "1.2.3 ",
	}
	for _, version := range invalid {
		if _, err := compareReleaseVersions("1.0.0", version); err == nil {
			t.Errorf("compareReleaseVersions accepted invalid version %q", version)
		}
	}
}

func TestChecksumForVSTodoAsset(t *testing.T) {
	expected := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	manifest := expected + "  vstodo_0.2.1_windows_amd64.zip\n"
	got, err := checksumForVSTodoAsset(manifest, "vstodo_0.2.1_windows_amd64.zip")
	if err != nil {
		t.Fatal(err)
	}
	if got != expected {
		t.Fatalf("checksumForVSTodoAsset() = %q, want %q", got, expected)
	}
	if _, err := checksumForVSTodoAsset(manifest, "missing.zip"); err == nil {
		t.Fatal("checksumForVSTodoAsset accepted a missing asset")
	}
}

func TestValidateVSTodoDownloadURL(t *testing.T) {
	tests := []struct {
		address string
		wantErr bool
	}{
		{"https://github.com/SneppX/vstodo/releases/download/v1.2.3/checksums.txt", false},
		{"https://release-assets.githubusercontent.com/github-production-release-asset/file", false},
		{"https://objects.githubusercontent.com/github-production/file", false},
		{"https://evil.githubusercontent.com/file", true},
		{"https://github.com.evil.example/file", true},
		{"http://github.com/SneppX/vstodo/file", true},
		{"https://user:pass@github.com/SneppX/vstodo/file", true},
		{"https://github.com:8443/SneppX/vstodo/file", true},
	}
	for _, test := range tests {
		err := validateVSTodoDownloadURL(test.address)
		if (err != nil) != test.wantErr {
			t.Errorf("validateVSTodoDownloadURL(%q) error = %v, wantErr %v", test.address, err, test.wantErr)
		}
	}
}
