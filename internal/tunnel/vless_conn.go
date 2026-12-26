package tunnel

import (
	"io"
	"net"
	"sync/atomic"
)

// bufferedConn yields the bytes already read from the header first, then the
// rest of the connection, so nothing is lost after PeekVLESSUUID.
type bufferedConn struct {
	net.Conn
	r io.Reader
}

func (b *bufferedConn) Read(p []byte) (int, error) {
	return b.r.Read(p)
}

// labelCounter counts bytes that cross the connection, for the label totals.
// up counts bytes read from the local device, down counts bytes written to it.
type labelCounter struct {
	net.Conn
	up   atomic.Int64
	down atomic.Int64
}

func (c *labelCounter) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.up.Add(int64(n))
	return n, err
}

func (c *labelCounter) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.down.Add(int64(n))
	return n, err
}

// CloseWrite passes the half-close through, so the peer still sees EOF.
func (c *labelCounter) CloseWrite() error {
	if cw, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}
