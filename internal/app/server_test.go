package app

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

type pipeListener struct {
	net.Conn
	accepted bool
	closed   chan struct{}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	if !l.accepted {
		l.accepted = true
		return l.Conn, nil
	}
	<-l.closed
	return nil, net.ErrClosed
}
func (l *pipeListener) Addr() net.Addr { return l.LocalAddr() }
func (l *pipeListener) Close() error   { close(l.closed); return nil }

func TestShutdown(t *testing.T) {
	server, peer := net.Pipe()
	defer peer.Close()
	l := &pipeListener{Conn: server, closed: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- serve(ctx, l, InitRouter(nil, nil)) }()
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) { return peer, nil }}}
	resp, err := client.Get("http://test/api/v1/health-check")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown timeout")
	}
}
