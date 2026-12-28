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
	"time"

	"github.com/gorilla/websocket"
)

func TestEveryTickIsOnItsOwnLine(t *testing.T) {
	if os.Getenv("TICK_TEST_ADDR") != "" {
		// The part that runs in a process of its own, because it may exit.
		websocket.DefaultDialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
		flag.CommandLine = flag.NewFlagSet("ticker", flag.ExitOnError)
		os.Args = []string{"ticker", "-addr", os.Getenv("TICK_TEST_ADDR")}
		wsClient()
		os.Exit(0)
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		time.Sleep(2500 * time.Millisecond)
		conn.Close()
	}))
	defer server.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestEveryTickIsOnItsOwnLine$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TICK_TEST_ADDR="+strings.TrimPrefix(server.URL, "https://"))
	out, _ := cmd.Output()
	ticks := 0
	for _, line := range strings.SplitAfter(string(out), "\n") {
		if n := strings.Count(line, "new tick: "); n > 1 || n == 1 && !strings.HasSuffix(line, "\n") {
			t.Errorf("a tick shares its line or has no line break: %q", line)
		}
		ticks += strings.Count(line, "new tick: ")
	}
	if ticks < 2 {
		t.Errorf("want at least 2 ticks, output %q", out)
	}
}
