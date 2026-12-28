package main

import (
	"crypto/tls"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestLostConnectionIsAnError(t *testing.T) {
	if os.Getenv("LOST_TEST_ADDR") != "" {
		// The part that runs in a process of its own, because it may exit.
		websocket.DefaultDialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
		flag.CommandLine = flag.NewFlagSet("ticker", flag.ExitOnError)
		os.Args = []string{"ticker", "-addr", os.Getenv("LOST_TEST_ADDR")}
		wsClient()
		os.Exit(0)
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		conn.Close()
	}))
	defer server.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLostConnectionIsAnError$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LOST_TEST_ADDR="+strings.TrimPrefix(server.URL, "https://"))
	out, _ := cmd.CombinedOutput()
	if code := cmd.ProcessState.ExitCode(); code != 1 || !strings.Contains(string(out), "read:") {
		t.Errorf("exit status %d after a lost connection, want 1, output %q", code, out)
	}
}
