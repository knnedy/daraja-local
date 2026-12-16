package network

import (
	"bufio"
	"crypto/tls"
	"net"
	"time"
)

// tlsRecord is the first byte of every TLS handshake; plain HTTP starts with a method's letter.
const tlsRecord = 0x16

// Mixed serves TLS and plain HTTP on one port: a connection whose first byte starts a TLS
// handshake is wrapped with cfg, any other is passed on as it is.
func Mixed(ln net.Listener, cfg *tls.Config) net.Listener {
	m := &mixed{Listener: ln, cfg: cfg, conns: make(chan net.Conn), errs: make(chan error, 1), done: make(chan struct{})}
	go m.accept()
	return m
}

type mixed struct {
	net.Listener
	cfg   *tls.Config
	conns chan net.Conn
	errs  chan error
	done  chan struct{}
}

func (m *mixed) accept() {
	for {
		c, err := m.Listener.Accept()
		if err != nil {
			m.errs <- err
			return
		}
		go m.classify(c) // a slow client must not hold up the others
	}
}

func (m *mixed) classify(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	r := bufio.NewReader(c)
	first, err := r.Peek(1)
	_ = c.SetReadDeadline(time.Time{})
	if err != nil {
		c.Close()
		return
	}
	var out net.Conn = &peeked{Conn: c, r: r}
	if first[0] == tlsRecord {
		out = tls.Server(out, m.cfg)
	}
	select {
	case m.conns <- out:
	case <-m.done:
		c.Close()
	}
}

func (m *mixed) Accept() (net.Conn, error) {
	select {
	case c := <-m.conns:
		return c, nil
	case err := <-m.errs:
		return nil, err
	}
}

func (m *mixed) Close() error {
	select {
	case <-m.done:
	default:
		close(m.done)
	}
	return m.Listener.Close()
}

// peeked is a connection whose first bytes were read into r to look at them.
type peeked struct {
	net.Conn
	r *bufio.Reader
}

func (p *peeked) Read(b []byte) (int, error) { return p.r.Read(b) }
