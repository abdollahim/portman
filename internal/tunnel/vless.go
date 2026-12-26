package tunnel

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
)

// vlessHeaderLen is the version byte plus the 16-byte user UUID.
const vlessHeaderLen = 17

// vlessVersion is the only version the VLESS protocol defines.
const vlessVersion = 0

// ErrNotVLESS means the first bytes do not look like a VLESS request.
var ErrNotVLESS = errors.New("not a VLESS request header")

// PeekVLESSUUID reads the VLESS header from r without consuming it. It returns the
// UUID as lowercase text, and a reader that still yields every byte, so the stream
// can be forwarded unchanged.
func PeekVLESSUUID(r io.Reader) (string, io.Reader, error) {
	br := bufio.NewReaderSize(r, vlessHeaderLen)
	head, err := br.Peek(vlessHeaderLen)
	if err != nil {
		return "", br, fmt.Errorf("read VLESS header: %w", err)
	}
	if head[0] != vlessVersion {
		return "", br, ErrNotVLESS
	}
	return formatUUID(head[1:vlessHeaderLen]), br, nil
}

// formatUUID writes 16 bytes in the 8-4-4-4-12 text form.
func formatUUID(b []byte) string {
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// labelForConn is used by the relay: it peeks the header and returns the UUID, or ""
// when the header is missing or not VLESS. The caller keeps forwarding the stream.
func labelForConn(c net.Conn) (string, io.Reader) {
	uuid, rest, err := PeekVLESSUUID(c)
	if err != nil {
		return "", c
	}
	return uuid, rest
}
