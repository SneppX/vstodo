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
