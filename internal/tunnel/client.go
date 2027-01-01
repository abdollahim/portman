package tunnel

import (
	"crypto/tls"
	"log"
	"net"
	"time"

	"portman/internal/config"
	"portman/internal/logging"
)

// labelMap maps a lowercase UUID to its label and the device's client note.
type labelMap struct {
	labels  map[string]string
	unknown string
}

func newLabelMap(c *config.Categories) *labelMap {
	if c == nil || !c.Enabled {
		return nil
	}
	m := &labelMap{labels: map[string]string{}, unknown: c.Unknown()}
	for _, g := range c.Groups {
		for _, d := range g.Devices {
			m.labels[lower(d.UUID)] = d.Label
		}
	}
	return m
}

// lookup returns the label for a UUID, or the unknown label.
func (m *labelMap) lookup(uuid string) string {
	if l, ok := m.labels[uuid]; ok {
		return l
	}
	return m.unknown
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func RunClient(cfg config.Config) {
	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		log.Fatal(config.Hint(err))
	}
	defer listener.Close()

	var labels *labelMap
	if cfg.Stats.Enabled {
		labels = newLabelMap(cfg.Stats.Categories)
	}

	var pool *Pool
	if cfg.Pool.Enabled {
		pool = NewPool(cfg)
		defer pool.Close()
	}

	slots := newLimiter(cfg.MaxConn())
	logging.Logf("info", "client listening on %s, tunnel to %s (max %d connections, idle timeout %s)",
		cfg.ListenAddr, cfg.RemoteAddr, cfg.MaxConn(), cfg.IdleDuration())

	for {
		conn, err := listener.Accept()
		if err != nil {
			logging.Logf("error", "local accept failed: %v", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if !slots.acquire() {
			logging.Logf("warn", "connection limit %d reached, dropping local client %s", cfg.MaxConn(), conn.RemoteAddr())
			conn.Close()
			continue
		}
		go func() {
			defer slots.release()
			handleClientConn(conn, cfg, labels, pool)
		}()
	}
}

func handleClientConn(local net.Conn, cfg config.Config, labels *labelMap, pool *Pool) {
	id := connSeq.Add(1)
	start := time.Now()
	defer local.Close()

	logging.Logf("debug", "conn#%d accepted local client %s", id, local.RemoteAddr())

	// Read the VLESS UUID before dialing. The reader still yields every byte,
	// so the bytes forwarded to the bridge are exactly what the client sent.
	var stream net.Conn = local
	label := ""
	if labels != nil {
		uuid, rest, err := PeekVLESSUUID(local)
		if err != nil {
			logging.Logf("debug", "conn#%d no VLESS header: %v", id, err)
			label = labels.unknown
		} else {
			label = labels.lookup(lower(uuid))
		}
		stream = &bufferedConn{Conn: local, r: rest}
	}

	var remote *tls.Conn
	var err error
	if pool != nil {
		remote, err = pool.Take()
	} else {
		remote, err = dialTLSWithRetry(cfg)
	}
	if err != nil {
		logging.Logf("error", "conn#%d TLS dial to %s failed: %v", id, cfg.RemoteAddr, err)
		return
	}
	defer remote.Close()

	logging.Logf("info", "conn#%d tunnel up to %s from local port %s", id, cfg.RemoteAddr, remote.LocalAddr())
	recorder.AddConn()

	if labels != nil {
		counted := &labelCounter{Conn: stream}
		relay(counted, remote, id, "local->remote", "remote->local", cfg.IdleDuration())
		recorder.AddLabel(label, counted.up.Load(), counted.down.Load())
	} else {
		relay(stream, remote, id, "local->remote", "remote->local", cfg.IdleDuration())
	}

	logging.Logf("info", "conn#%d closed after %s", id, time.Since(start).Round(time.Millisecond))
}
