package platform

import (
	"io"
	"net"
	"sync"

	"golang.org/x/sync/errgroup"
)

func proxyTCP(left, right net.Conn) error {
	closeBoth := sync.OnceFunc(func() {
		_ = left.Close()
		_ = right.Close()
	})
	defer closeBoth()
	copyStream := func(dst, src net.Conn) error {
		if _, err := io.Copy(dst, src); err != nil {
			// Only a clean EOF allows the reverse stream to keep sending.
			closeBoth()
			return err
		}
		closeWrite(dst)
		closeRead(src)
		return nil
	}
	var group errgroup.Group
	group.Go(func() error { return copyStream(left, right) })
	group.Go(func() error { return copyStream(right, left) })
	return group.Wait()
}

func closeWrite(conn net.Conn) {
	if halfCloser, ok := conn.(interface{ CloseWrite() error }); ok {
		_ = halfCloser.CloseWrite()
	}
}

func closeRead(conn net.Conn) {
	if halfCloser, ok := conn.(interface{ CloseRead() error }); ok {
		_ = halfCloser.CloseRead()
	}
}
