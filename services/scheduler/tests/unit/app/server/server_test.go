package server_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/app/server"
)

func TestRunReturnsListenFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	srv := &http.Server{Addr: listener.Addr().String(), Handler: http.NewServeMux()}
	if err := server.Run(srv, time.Second, zap.NewNop()); err == nil {
		t.Fatal("an occupied address must fail the run")
	}
}

func TestShutdownReportsDrainFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close()

	release := make(chan struct{})
	srv := &http.Server{Addr: address, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	})}
	stopped := make(chan error, 1)
	go func() { stopped <- srv.ListenAndServe() }()
	active := make(chan struct{})
	go func() {
		for range 50 {
			conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
			if err == nil {
				_, _ = conn.Write([]byte("GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"))
				close(active)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		close(active)
	}()
	<-active
	time.Sleep(20 * time.Millisecond)

	if err := server.Shutdown(srv, time.Millisecond, zap.NewNop()); err == nil {
		t.Fatal("an active handler must fail the drain")
	}
	close(release)
	if err := <-stopped; err != nil && !errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("serve after release: %v", err)
	}
}

func TestShutdownDrainsTheServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	srv := &http.Server{Addr: address, Handler: http.NewServeMux()}
	stopped := make(chan error, 1)
	go func() { stopped <- srv.ListenAndServe() }()

	for range 50 {
		conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := server.Shutdown(srv, time.Second, nil); err != nil {
		t.Fatalf("a second shutdown must be harmless: %v", err)
	}
	if err := <-stopped; !errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("ListenAndServe = %v", err)
	}
}
