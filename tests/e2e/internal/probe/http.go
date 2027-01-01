package probe

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func HTTPServer(t *testing.T) string {
	t.Helper()
	return httpServer(t, nil)
}

func StartHTTPAt(t *testing.T, address string) {
	t.Helper()
	l, err := net.Listen("tcp4", address)
	if err != nil {
		t.Fatal(err)
	}
	httpServer(t, l)
}

func httpServer(t *testing.T, listener net.Listener) string {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/echo" || r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Acceptance", "loopback")
		_, _ = io.Copy(w, r.Body)
	}))
	if listener != nil {
		_ = s.Listener.Close()
		s.Listener = listener
	}
	s.Start()
	t.Cleanup(s.Close)
	return s.Listener.Addr().String()
}

func HTTP(addr string, payload []byte) error {
	return HTTPVia("", addr, payload)
}
func HTTPVia(proxy, addr string, payload []byte) error {
	tr := &http.Transport{DisableKeepAlives: true}
	if proxy != "" {
		tr.Proxy = http.ProxyURL(&url.URL{Scheme: "socks5", Host: proxy})
	}
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 4 * time.Second}
	resp, err := client.Post("http://"+addr+"/echo", "application/octet-stream", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(len(payload)+1)))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Acceptance") != "loopback" || !bytes.Equal(body, payload) {
		return fmt.Errorf("HTTP response mismatch: status=%d bytes=%d", resp.StatusCode, len(body))
	}
	return nil
}
