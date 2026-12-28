package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvFileIsOptional(t *testing.T) {
	if os.Getenv("ENV_TEST_CHILD") != "" {
		// The part that runs in a process of its own, because it may exit.
		fmt.Println("value=" + getEnvVariable("ENV_TEST_VALUE"))
		os.Exit(0)
	}

	run := func(dir string) (string, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestEnvFileIsOptional$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "ENV_TEST_CHILD=1", "ENV_TEST_VALUE=exported")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	out, err := run(t.TempDir())
	if err != nil || !strings.Contains(out, "value=exported") {
		t.Errorf("without a .env file: %v, output %q", err, out)
	}

	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, ".env"), []byte("no equals sign"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := run(broken); err == nil {
		t.Errorf("a broken .env file was accepted, output %q", out)
	}
}
