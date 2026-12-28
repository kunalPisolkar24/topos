package boot_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/boot"
	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
)

var errLifecycle = errors.New("drain failed")

func setDevEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ENV_TYPE", "dev")
}

func TestRunReportsLoadFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", "99999")
	if err := boot.Run(); err == nil {
		t.Fatal("Run must fail when the config is incomplete")
	}
}

func TestRunReportsBootFailure(t *testing.T) {
	t.Setenv("ENV_TYPE", "unknown")
	if err := boot.Run(); err == nil {
		t.Fatal("Run must fail on a bad flick")
	}
}

func TestRunServesUntilTermination(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	setDevEnv(t)
	t.Setenv("PORT", strconv.Itoa(port))

	done := make(chan error, 1)
	go func() { done <- boot.Run() }()

	for range 100 {
		conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not drain after SIGTERM")
	}
}

func TestLifecycleDrainsInOrder(t *testing.T) {
	lifecycle := boot.NewLifecycle(nil)
	var order []string
	lifecycle.Add("first", time.Second, func(context.Context) error {
		order = append(order, "first")
		return nil
	})
	lifecycle.Add("second", time.Second, func(context.Context) error {
		order = append(order, "second")
		return errLifecycle
	})
	lifecycle.Drain()
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Fatalf("unexpected drain order: %v", order)
	}
}

func TestNewHTTPServer(t *testing.T) {
	srv := boot.NewHTTPServer(config.Config{Port: 9123}, http.NewServeMux())
	if srv.Addr != ":9123" {
		t.Fatalf("unexpected address: %s", srv.Addr)
	}
}
