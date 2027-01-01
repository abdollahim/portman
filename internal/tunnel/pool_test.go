package tunnel

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"testing"
	"time"

	"portman/internal/config"
)

// startTLSServer accepts TLS connections on loopback and counts them.
func startTLSServer(t *testing.T, accepted chan<- struct{}) string {
	t.Helper()
	cert := selfSignedCert(t)

	pool := x509.NewCertPool()
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	pool.AddCert(leaf)
	testRootCAs = pool
	t.Cleanup(func() { testRootCAs = nil })

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			accepted <- struct{}{}
			go func() {
				if tc, ok := c.(*tls.Conn); ok {
					_ = tc.Handshake()
				}
				_ = c
			}()
		}
	}()
	return ln.Addr().String()
}

func TestPoolOpensNothingUntilTaken(t *testing.T) {
	accepted := make(chan struct{}, 16)
	addr := startTLSServer(t, accepted)
	cfg := config.Config{Mode: "client", RemoteAddr: addr, ServerName: "127.0.0.1", Pool: config.Pool{Enabled: true, Size: 2}}
	p := NewPool(cfg)
	defer p.Close()

	select {
	case <-accepted:
		t.Fatal("pool dialed before any connection was taken")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestPoolTakeRefillsInBackground(t *testing.T) {
	accepted := make(chan struct{}, 16)
	addr := startTLSServer(t, accepted)
	cfg := config.Config{Mode: "client", RemoteAddr: addr, ServerName: "127.0.0.1", Pool: config.Pool{Enabled: true, Size: 2}}
	p := NewPool(cfg)
	defer p.Close()

	c, err := p.Take()
	if err != nil {
		t.Fatal(err)
	}
	c.Close()

	got := 0
	deadline := time.After(3 * time.Second)
	for got < 2 {
		select {
		case <-accepted:
			got++
		case <-deadline:
			t.Fatalf("pool refilled %d connections, want 2", got)
		}
	}
}

func TestPoolDropsIdleConnections(t *testing.T) {
	accepted := make(chan struct{}, 16)
	addr := startTLSServer(t, accepted)
	cfg := config.Config{Mode: "client", RemoteAddr: addr, ServerName: "127.0.0.1",
		Pool: config.Pool{Enabled: true, Size: 1, IdleTimeout: "300ms"}}
	p := NewPool(cfg)
	defer p.Close()

	c, err := p.Take()
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	<-accepted
	time.Sleep(900 * time.Millisecond)

	p.mu.Lock()
	n := len(p.ready)
	p.mu.Unlock()
	if n != 0 {
		t.Fatalf("idle connections not dropped: %d still ready", n)
	}
}

// keep net imported for the helper above when the test file is trimmed
var _ net.Listener
