package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestHelpWorksOutsideRepository(t *testing.T) {
	cases := [][]string{
		{"--help"},
		{"-h"},
		{"help"},
		{"help", "status"},
		{"status", "--help"},
	}
	for _, args := range cases {
		name := strings.Join(args, "_")
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=TestCLIHelpHelperProcess")
			cmd.Dir = t.TempDir()
			cmd.Env = append(os.Environ(),
				"VSTODO_CLI_HELP_HELPER=1",
				"VSTODO_CLI_ARGS="+strings.Join(args, "\x1f"),
			)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("help command failed: %v\n%s", err, output)
			}
			if strings.Contains(string(output), "not a vstodo repository") {
				t.Fatalf("global help tried to open a repository:\n%s", output)
			}
			if !strings.Contains(string(output), "Usage: vstodo") {
				t.Fatalf("help output is missing usage:\n%s", output)
			}
		})
	}
}

func TestCLIHelpHelperProcess(t *testing.T) {
	if os.Getenv("VSTODO_CLI_HELP_HELPER") != "1" {
		return
	}
	args := strings.Split(os.Getenv("VSTODO_CLI_ARGS"), "\x1f")
	os.Args = append([]string{"vstodo"}, args...)
	main()
	os.Exit(0)
}
