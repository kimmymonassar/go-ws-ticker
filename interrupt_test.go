package main

import (
	"flag"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestInterruptWhileConnecting(t *testing.T) {
	if addr := os.Getenv("INTERRUPT_TEST_ADDR"); addr != "" {
		// The part that runs in a process of its own, because it gets the signal.
		flag.CommandLine = flag.NewFlagSet("ticker", flag.ExitOnError)
		os.Args = []string{"ticker", "-addr", addr}
		wsClient()
		os.Exit(0)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Go can't send an interrupt to another process on Windows")
	}

	// A server that accepts the connection and then never says anything.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestInterruptWhileConnecting$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "INTERRUPT_TEST_ADDR="+listener.Addr().String())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}

	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		<-ended
		t.Error("still running 5 seconds after the interrupt")
	}
}
