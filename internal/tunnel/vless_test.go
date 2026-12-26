package tunnel

import (
	"bytes"
	"io"
	"testing"
)

func TestPeekVLESSUUIDReadsHeaderAndKeepsStream(t *testing.T) {
	uuid := []byte{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
	payload := []byte("GET / HTTP/1.1\r\n")
	in := append(append([]byte{0}, uuid...), payload...)

	got, rest, err := PeekVLESSUUID(bytes.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if got != "12345678-9abc-def0-1122-334455667788" {
		t.Fatalf("uuid = %s", got)
	}
	all, err := io.ReadAll(rest)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(all, in) {
		t.Fatalf("stream changed after peek: got %d bytes, want %d", len(all), len(in))
	}
}

func TestPeekVLESSRejectsNonVLESS(t *testing.T) {
	in := append([]byte{0x16}, make([]byte, 16)...)
	if _, _, err := PeekVLESSUUID(bytes.NewReader(in)); err != ErrNotVLESS {
		t.Fatalf("err = %v, want ErrNotVLESS", err)
	}
}

func TestPeekVLESSShortHeader(t *testing.T) {
	if _, _, err := PeekVLESSUUID(bytes.NewReader([]byte{0, 1, 2})); err == nil {
		t.Fatal("expected an error for a short header")
	}
}
