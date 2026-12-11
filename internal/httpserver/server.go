package httpserver

import (
	"net/http"
	"time"
)

const (
	// DefaultReadTimeout bounds the time a client may take to send the whole request (headers and body).
	// It must stay above the API server webhook timeout (10s by default) so legitimate
	// admission requests are never cut off, while still severing slow-body clients.
	DefaultReadTimeout = 15 * time.Second
	// DefaultWriteTimeout bounds the time to write the response. 30s is the maximum
	// timeoutSeconds the API server allows for an admission webhook.
	DefaultWriteTimeout = 30 * time.Second

	// readHeaderTimeout bounds the time a client may take to send request headers.
	readHeaderTimeout = 10 * time.Second
	// idleTimeout matches http.DefaultTransport keep-alive timeout.
	idleTimeout = 90 * time.Second
)

// Timeouts configures the request deadlines of the server.
// Zero values fall back to the defaults, so the timeouts can never be disabled.
type Timeouts struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// New returns a new server with sane defaults.
// ReadTimeout and WriteTimeout are always set so that clients that drip the request
// body (slow-body / slowloris style) cannot hold connections and goroutines indefinitely.
func New(handler http.Handler, t Timeouts) *http.Server {
	if t.ReadTimeout <= 0 {
		t.ReadTimeout = DefaultReadTimeout
	}
	if t.WriteTimeout <= 0 {
		t.WriteTimeout = DefaultWriteTimeout
	}

	return &http.Server{
		Handler:           handler,
		MaxHeaderBytes:    1 << 20,
		ReadHeaderTimeout: min(readHeaderTimeout, t.ReadTimeout),
		ReadTimeout:       t.ReadTimeout,
		WriteTimeout:      t.WriteTimeout,
		IdleTimeout:       idleTimeout,
	}
}
