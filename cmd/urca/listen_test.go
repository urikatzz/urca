package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"urca/internal/autostart"
)

const (
	helperAddress = "URCA_TEST_ADDRESS"
	helperRun     = "URCA_TEST_RUN"
)

// TestListenHelper is the server that TestReloadKeepsTheProcess runs.
func TestListenHelper(t *testing.T) {
	address := os.Getenv(helperAddress)
	if address == "" {
		t.Skip("only runs inside another test")
	}
	run := os.Getenv(helperRun)
	_ = os.Setenv(helperRun, run+"I") // The next program in this process sees it.
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintf(w, "%d %s", os.Getpid(), run) })
	if err := listen(&http.Server{Addr: address, Handler: mux}, func(ctx context.Context) { <-ctx.Done() }); err != nil {
		t.Fatal(err)
	}
}

func TestReloadKeepsTheProcess(t *testing.T) {
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := free.Addr().String()
	_ = free.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestListenHelper$")
	cmd.Env = append(os.Environ(), helperAddress+"="+address, helperRun+"=I")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })

	waitForAnswer(t, address, fmt.Sprintf("%d I", cmd.Process.Pid))
	if err := cmd.Process.Signal(autostart.ReloadSignal); err != nil {
		t.Fatal(err)
	}
	waitForAnswer(t, address, fmt.Sprintf("%d II", cmd.Process.Pid))
}

func waitForAnswer(t *testing.T, address, want string) {
	t.Helper()
	var got string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(30 * time.Millisecond) {
		resp, err := http.Get("http://" + address)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if got = string(body); got == want {
			return
		}
	}
	t.Fatalf("got %q, want %q", got, want)
}
