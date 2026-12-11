package httpserver_test

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/kyma-project/kim-snatch/internal/httpserver"
)

func TestNewSetsDefaultTimeouts(t *testing.T) {
	srv := httpserver.New(http.NewServeMux(), httpserver.Timeouts{})

	if srv.ReadTimeout <= 0 {
		t.Error("ReadTimeout must be set")
	}
	if srv.WriteTimeout <= 0 {
		t.Error("WriteTimeout must be set")
	}
	if srv.ReadHeaderTimeout <= 0 || srv.ReadHeaderTimeout > srv.ReadTimeout {
		t.Errorf("ReadHeaderTimeout %v must be set and not exceed ReadTimeout %v", srv.ReadHeaderTimeout, srv.ReadTimeout)
	}
	// must exceed the default API server webhook timeout (10s) to not cut off valid requests
	if srv.ReadTimeout <= 10*time.Second {
		t.Errorf("ReadTimeout %v must be above the 10s default webhook timeout", srv.ReadTimeout)
	}
}

func TestNewAppliesConfiguredTimeouts(t *testing.T) {
	srv := httpserver.New(http.NewServeMux(), httpserver.Timeouts{ReadTimeout: 20 * time.Second, WriteTimeout: 25 * time.Second})

	if srv.ReadTimeout != 20*time.Second || srv.WriteTimeout != 25*time.Second {
		t.Errorf("configured timeouts not applied: read=%v write=%v", srv.ReadTimeout, srv.WriteTimeout)
	}
}

func TestNewNeverDisablesTimeouts(t *testing.T) {
	srv := httpserver.New(http.NewServeMux(), httpserver.Timeouts{ReadTimeout: -1, WriteTimeout: -1})

	if srv.ReadTimeout != httpserver.DefaultReadTimeout || srv.WriteTimeout != httpserver.DefaultWriteTimeout {
		t.Errorf("non-positive timeouts must fall back to defaults: read=%v write=%v", srv.ReadTimeout, srv.WriteTimeout)
	}
}

func TestReadHeaderTimeoutNeverExceedsReadTimeout(t *testing.T) {
	srv := httpserver.New(http.NewServeMux(), httpserver.Timeouts{ReadTimeout: 3 * time.Second})

	if srv.ReadHeaderTimeout > srv.ReadTimeout {
		t.Errorf("ReadHeaderTimeout %v exceeds ReadTimeout %v", srv.ReadHeaderTimeout, srv.ReadTimeout)
	}
}

// TestSlowBodyConnectionIsSevered verifies a client that sends valid headers and
// then drips (or stops sending) the body is disconnected once ReadTimeout elapses.
func TestSlowBodyConnectionIsSevered(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
	})
	srv := httpserver.New(handler, httpserver.Timeouts{ReadTimeout: 300 * time.Millisecond}) // shortened to keep the test fast

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// complete headers announcing a body that is never fully sent
	if _, err := fmt.Fprintf(conn, "POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 1000\r\n\r\npartial"); err != nil {
		t.Fatal(err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	start := time.Now()
	_, err = io.Copy(io.Discard, conn) // returns when the server closes the connection
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Fatal("server did not sever the slow-body connection within the deadline")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("connection closed too late: %v", elapsed)
	}
}
