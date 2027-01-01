package tunnel

import (
	"crypto/tls"
	"sync"
	"time"

	"portman/internal/config"
	"portman/internal/logging"
)

// pooled is one warm TLS connection and when it finished its handshake.
type pooled struct {
	conn  *tls.Conn
	ready time.Time
}

// Pool holds warm TLS connections to the bridge. A taken connection is used for one
// local connection and then closed, so the wire protocol does not change.
type Pool struct {
	cfg     config.Config
	size    int
	idle    time.Duration
	mu      sync.Mutex
	ready   []pooled
	filling int
	closed  bool
}

// NewPool creates an empty pool. It opens nothing until a connection is taken.
func NewPool(cfg config.Config) *Pool {
	return &Pool{cfg: cfg, size: cfg.Pool.PoolSize(), idle: cfg.Pool.PoolIdle()}
}

// Take returns a warm connection if one is ready, and starts refilling in the
// background. When the pool is empty it dials directly, so a request never waits on the pool.
func (p *Pool) Take() (*tls.Conn, error) {
	p.mu.Lock()
	var c *tls.Conn
	for len(p.ready) > 0 {
		last := p.ready[len(p.ready)-1]
		p.ready = p.ready[:len(p.ready)-1]
		if time.Since(last.ready) > p.idle {
			last.conn.Close()
			continue
		}
		c = last.conn
		break
	}
	p.mu.Unlock()

	p.refill()

	if c != nil {
		return c, nil
	}
	return dialTLSWithRetry(p.cfg)
}

// refill starts background dials until the pool and the dials in flight
// together reach the target size.
func (p *Pool) refill() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	for len(p.ready)+p.filling < p.size {
		p.filling++
		go p.dialOne()
	}
}

// dialOne opens one connection and adds it to the pool.
func (p *Pool) dialOne() {
	c, err := dialTLS(p.cfg, dialTimeout)
	p.mu.Lock()
	p.filling--
	if err != nil || p.closed {
		p.mu.Unlock()
		if err != nil {
			logging.Logf("debug", "pool dial failed: %v", err)
		}
		if c != nil {
			c.Close()
		}
		return
	}
	p.ready = append(p.ready, pooled{conn: c, ready: time.Now()})
	p.mu.Unlock()
	p.expireLater()
}

// expireLater closes connections that stay unused past the idle timeout.
func (p *Pool) expireLater() {
	time.AfterFunc(p.idle, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		kept := p.ready[:0]
		for _, pc := range p.ready {
			if time.Since(pc.ready) >= p.idle {
				pc.conn.Close()
				continue
			}
			kept = append(kept, pc)
		}
		p.ready = kept
	})
}

// Close stops refilling and closes every warm connection.
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for _, pc := range p.ready {
		pc.conn.Close()
	}
	p.ready = nil
}
