package checks

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

// selfSignedForTest creates a short-lived self-signed certificate for 127.0.0.1.
func selfSignedForTest(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func TestCheckHandshakeOKAndFail(t *testing.T) {
	cert := selfSignedForTest(t)
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				if tc, ok := c.(*tls.Conn); ok {
					_ = tc.Handshake()
				}
				c.Close()
			}()
		}
	}()

	tc := &tls.Config{InsecureSkipVerify: true}
	good := CheckHandshake(ln.Addr().String(), "127.0.0.1", tc, 5*time.Second)
	if !good.OK {
		t.Fatalf("expected a handshake to succeed: %v", good.Err)
	}

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := pc.LocalAddr().String()
	pc.Close()
	bad := CheckHandshake(closed, "127.0.0.1", tc, 2*time.Second)
	if bad.OK {
		t.Fatal("expected a failure against a closed port")
	}

	if good.Phase != PhaseDone {
		t.Fatalf("successful handshake phase = %q, want %q", good.Phase, PhaseDone)
	}

	if bad.Phase != PhaseTCP {
		t.Fatalf("closed-port phase = %q, want %q", bad.Phase, PhaseTCP)
	}
}
