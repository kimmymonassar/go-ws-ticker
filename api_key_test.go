package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPIKeyIsNotPrinted(t *testing.T) {
	if os.Getenv("API_KEY_TEST_CHILD") != "" {
		// The part that runs in a process of its own, because it exits.
		// Nothing listens on port 1, so the connection fails at once.
		flag.CommandLine = flag.NewFlagSet("ticker", flag.ExitOnError)
		os.Args = []string{"ticker", "-addr", "127.0.0.1:1"}
		main()
		os.Exit(0)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("API_KEY=made-up-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAPIKeyIsNotPrinted$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "API_KEY_TEST_CHILD="+"1")
	out, _ := cmd.CombinedOutput()
	if strings.Contains(string(out), "made-up-key") || !strings.Contains(string(out), "connecting to") {
		t.Errorf("the key was printed, or the program did not start: %q", out)
	}
}
