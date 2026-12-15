package checks

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Handshake phases, in order. The phase where a handshake stops says what happened.
const (
	PhaseTCP   = "tcp"   // the TCP connection did not open
	PhaseSent  = "sent"  // the ClientHello was written, but no reply bytes arrived
	PhaseReply = "reply" // reply bytes arrived, but the handshake did not finish
	PhaseDone  = "done"  // the handshake completed
)

// HandshakeResult is the outcome of one TLS handshake to the bridge.
type HandshakeResult struct {
	Addr       string
	OK         bool
	Phase      string
	Cause      string
	Elapsed    time.Duration // total time for the attempt
	TCPTime    time.Duration // time to open the TCP connection
	SentBytes  int           // ClientHello and any other bytes written
	RecvBytes  int           // bytes received from the server
	FirstReply time.Duration // time from the first write to the first received byte
	Err        error
}

// countConn counts bytes in each direction and records when they start moving.
type countConn struct {
	net.Conn
	mu        sync.Mutex
	sent      int
	recv      int
	sentAt    time.Time
	firstRecv time.Time
}

func (c *countConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	if c.sentAt.IsZero() {
		c.sentAt = time.Now()
	}
	c.mu.Unlock()

	n, err := c.Conn.Write(p)

	c.mu.Lock()
	c.sent += n
	c.mu.Unlock()
	return n, err
}

func (c *countConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.mu.Lock()
		c.recv += n
		if c.firstRecv.IsZero() {
			c.firstRecv = time.Now()
		}
		c.mu.Unlock()
	}
	return n, err
}

// CheckHandshake opens TCP to addr, completes a TLS handshake with serverName,
// and reports where the attempt stopped if it fails.
func CheckHandshake(addr, serverName string, tc *tls.Config, timeout time.Duration) HandshakeResult {
	start := time.Now()
	res := HandshakeResult{Addr: addr}

	raw, err := net.DialTimeout("tcp", addr, timeout)
	res.TCPTime = time.Since(start)
	if err != nil {
		res.Phase = PhaseTCP
		res.Cause = classify(err)
		res.Err = err
		res.Elapsed = time.Since(start)
		return res
	}
	defer raw.Close()
	_ = raw.SetDeadline(start.Add(timeout))

	cc := &countConn{Conn: raw}
	cfg := tc.Clone()
	cfg.ServerName = serverName
	conn := tls.Client(cc, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err = conn.HandshakeContext(ctx)
	res.Elapsed = time.Since(start)

	cc.mu.Lock()
	res.SentBytes = cc.sent
	res.RecvBytes = cc.recv
	if !cc.firstRecv.IsZero() && !cc.sentAt.IsZero() {
		res.FirstReply = cc.firstRecv.Sub(cc.sentAt)
	}
	cc.mu.Unlock()

	if err == nil {
		conn.Close()
		res.OK = true
		res.Phase = PhaseDone
		return res
	}

	res.Err = err
	res.Cause = classify(err)
	if res.RecvBytes > 0 {
		res.Phase = PhaseReply
	} else {
		res.Phase = PhaseSent
	}
	return res
}

// classify turns an error into a short cause.
func classify(err error) string {
	var ne net.Error
	switch {
	case errors.As(err, &ne) && ne.Timeout(), errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection refused"
	case errors.Is(err, syscall.ECONNRESET):
		return "connection reset by peer"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "connection closed by peer"
	}
	msg := err.Error()
	if strings.Contains(msg, "certificate") || strings.Contains(msg, "x509") {
		return "certificate error"
	}
	return "error"
}

// HandshakeLine formats the result as one line for the report.
func HandshakeLine(r HandshakeResult) string {
	head := "bridge TLS handshake (" + r.Addr + "): "
	if r.OK {
		return head + fmt.Sprintf("OK in %s (TCP %s, ClientHello %d B, reply %d B, first reply after %s)",
			ms(r.Elapsed), ms(r.TCPTime), r.SentBytes, r.RecvBytes, ms(r.FirstReply))
	}
	return head + fmt.Sprintf("FAILED at %s: %s after %s (TCP %s, sent %d B, received %d B, first reply after %s; error: %v)",
		phaseText(r.Phase), r.Cause, ms(r.Elapsed), ms(r.TCPTime),
		r.SentBytes, r.RecvBytes, ms(r.FirstReply), r.Err)
}

func phaseText(p string) string {
	switch p {
	case PhaseTCP:
		return "TCP connect"
	case PhaseSent:
		return "waiting for the server's reply to the ClientHello"
	case PhaseReply:
		return "receiving the server's reply (handshake unfinished)"
	case PhaseDone:
		return "complete"
	}
	return p
}

func ms(d time.Duration) string {
	if d == 0 {
		return "none"
	}
	return d.Round(time.Millisecond).String()
}
