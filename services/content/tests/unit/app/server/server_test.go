package server_test

import (
	"errors"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/app/server"
	"go.uber.org/zap"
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

func TestShutdownDrains(t *testing.T) {
	if err := server.Shutdown(&http.Server{}, time.Second, zap.NewNop()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

type failingListener struct {
	started   chan struct{}
	closed    chan struct{}
	startOnce sync.Once
}

func (l *failingListener) Accept() (net.Conn, error) {
	l.startOnce.Do(func() { close(l.started) })
	<-l.closed
	return nil, net.ErrClosed
}

func (l *failingListener) Close() error {
	close(l.closed)
	return errors.New("close failed")
}

func (l *failingListener) Addr() net.Addr {
	return &net.TCPAddr{}
}

func TestShutdownReportsIncompleteDrain(t *testing.T) {
	listener := &failingListener{started: make(chan struct{}), closed: make(chan struct{})}
	srv := &http.Server{}
	go func() { _ = srv.Serve(listener) }()
	<-listener.started

	if err := server.Shutdown(srv, time.Second, zap.NewNop()); err == nil {
		t.Fatal("listener close failure did not reach the caller")
	}
}
