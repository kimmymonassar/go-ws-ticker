package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddressComesFromWSURL(t *testing.T) {
	if os.Getenv("WS_URL_TEST_CHILD") != "" {
		// The part that runs in a process of its own, because it exits.
		flag.CommandLine = flag.NewFlagSet("ticker", flag.ExitOnError)
		os.Args = append([]string{"ticker"}, strings.Fields(os.Getenv("WS_URL_TEST_ARGS"))...)
		wsClient()
		os.Exit(0)
	}

	// Nothing listens on port 1, so every connection fails at once.
	for _, c := range []struct{ name, wsURL, args, want string }{
		{"from .env", "ws://127.0.0.1:1", "", "connecting to ws://127.0.0.1:1/ws/btcusdt@aggTrade"},
		{"-addr wins", "ws://127.0.0.1:1", "-addr localhost:1", "connecting to wss://localhost:1/ws/btcusdt@aggTrade"},
		{"no scheme", "127.0.0.1:1", "", "is not a URL such as"},
		{"host name without scheme", "localhost:1", "", "is not a URL such as"},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("WS_URL="+c.wsURL), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestAddressComesFromWSURL$")
		cmd.Dir = dir
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "WS_URL=") {
				cmd.Env = append(cmd.Env, e)
			}
		}
		cmd.Env = append(cmd.Env, "WS_URL_TEST_CHILD=1", "WS_URL_TEST_ARGS="+c.args)
		out, _ := cmd.CombinedOutput()
		if !strings.Contains(string(out), c.want) {
			t.Errorf("%s: want %q in output %q", c.name, c.want, out)
		}
	}
}
