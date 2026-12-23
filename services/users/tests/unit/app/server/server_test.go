package server_test

import (
	"go.uber.org/zap"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/app/server"
)

func TestRunReturnsListenerError(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	srv := &http.Server{Addr: listener.Addr().String()}
	if err := server.Run(srv, time.Second, zap.NewNop()); err == nil {
		t.Fatal("listener failure did not reach the caller")
	}
}

func TestRunDrainsOnSignal(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()

	srv := &http.Server{Addr: addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})}

	done := make(chan error, 1)
	go func() { done <- server.Run(srv, 5*time.Second, zap.NewNop()) }()

	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get("http://" + addr + "/health")
		if err == nil {
			_ = resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server never became reachable")
		}
		time.Sleep(20 * time.Millisecond)
	}

	pid, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatalf("FindProcess: %v", err)
	}
	if err := pid.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("signal self: %v", err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run after signal = %v, want graceful nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after SIGTERM")
	}
}
