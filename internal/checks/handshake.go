package checks

import (
	"crypto/tls"
	"net"
	"time"
)

// HandshakeResult is the outcome of one TLS handshake to the bridge.
type HandshakeResult struct {
	Addr    string
	OK      bool
	Elapsed time.Duration
	Err     error
}

// CheckHandshake completes a TLS handshake to addr with serverName, using the
// given config, and reports whether it finished within timeout.
func CheckHandshake(addr, serverName string, tc *tls.Config, timeout time.Duration) HandshakeResult {
	start := time.Now()
	d := &net.Dialer{Timeout: timeout}

	cfg := tc.Clone()
	cfg.ServerName = serverName

	conn, err := tls.DialWithDialer(d, "tcp", addr, cfg)
	elapsed := time.Since(start)
	if err != nil {
		return HandshakeResult{Addr: addr, OK: false, Elapsed: elapsed, Err: err}
	}
	conn.Close()
	return HandshakeResult{Addr: addr, OK: true, Elapsed: elapsed}
}

// HandshakeLine formats the handshake result for the report.
func HandshakeLine(r HandshakeResult) string {
	if r.OK {
		return "bridge TLS handshake (" + r.Addr + "): OK in " + r.Elapsed.Round(time.Millisecond).String()
	}
	return "bridge TLS handshake (" + r.Addr + "): FAILED after " + r.Elapsed.Round(time.Millisecond).String() + " (" + r.Err.Error() + ")"
}
