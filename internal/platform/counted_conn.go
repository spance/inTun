package platform

import (
	"errors"
	"net"
	"sync/atomic"
)

type CountedConn struct {
	net.Conn
	upload   *atomic.Int64
	download *atomic.Int64
}

func NewCountedConn(conn net.Conn, upload, download *atomic.Int64) *CountedConn {
	return &CountedConn{
		Conn:     conn,
		upload:   upload,
		download: download,
	}
}

func (c *CountedConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.download.Add(int64(n))
	return n, err
}

func (c *CountedConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.upload.Add(int64(n))
	return n, err
}

// Embedding net.Conn alone hides the half-close methods of TCP and SSH streams.
func (c *CountedConn) CloseWrite() error {
	if stream, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return stream.CloseWrite()
	}
	return errors.ErrUnsupported
}

func (c *CountedConn) CloseRead() error {
	if stream, ok := c.Conn.(interface{ CloseRead() error }); ok {
		return stream.CloseRead()
	}
	return errors.ErrUnsupported
}
