package installer

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestShellPathQuotingPreventsExpansion(t *testing.T) {
	path := "/tmp/VSTodo $HOME; `touch compromised'"
	posix := quotePOSIXShell(path)
	want := "'/tmp/VSTodo $HOME; `touch compromised'\\'''"
	if posix != want {
		t.Fatalf("unexpected POSIX shell quoting: %s", posix)
	}
	fish := quoteFishShell(path)
	if !strings.Contains(fish, "$HOME") || !strings.Contains(fish, "\\'") {
		t.Fatalf("fish path was not quoted as a literal: %s", fish)
	}
}

func TestWindowsCleanupCommandDoesNotInterpolatePaths(t *testing.T) {
	paths := Paths{
		Installer: `C:\Users\A & B\vstodo-installer.exe`,
		BinDir:    `C:\Users\A & B\bin`,
		Root:      `C:\Users\A & B`,
	}
	program, args := windowsCleanupCommand(paths)
	if program != "powershell.exe" || len(args) != 4 || args[2] != "-Command" {
		t.Fatalf("unexpected cleanup command: %q %#v", program, args)
	}
	if strings.Contains(args[3], "A & B") || !strings.Contains(args[3], "FromBase64String") {
		t.Fatalf("cleanup paths are interpolated into PowerShell source: %s", args[3])
	}
	marker := "FromBase64String('"
	parts := strings.SplitN(args[3], marker, 2)
	if len(parts) != 2 {
		t.Fatalf("cleanup payload missing: %s", args[3])
	}
	encoded := strings.SplitN(parts[1], "')", 2)[0]
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || string(decoded) != paths.Installer+"\x00"+paths.BinDir+"\x00"+paths.Root {
		t.Fatalf("cleanup payload mismatch: %q, %v", decoded, err)
	}
}
