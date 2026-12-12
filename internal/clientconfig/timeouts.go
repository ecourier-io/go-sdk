// Package clientconfig resolves HTTP client settings shared by construction and the dialer.
package clientconfig

import (
	"net"
	"net/http"
	"time"
)

// Timeouts returns the connection dialer and request timeout with omitted settings defaulted.
func Timeouts(connect, request *time.Duration) (*net.Dialer, time.Duration) {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	if connect != nil {
		dialer.Timeout = *connect
	}
	if request != nil {
		return dialer, *request
	}
	return dialer, 100 * time.Second
}

// HTTPTransport builds a private connection pool with the client's connection timeout.
func HTTPTransport(dialer *net.Dialer) *http.Transport {
	var wire *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		wire = base.Clone()
	} else {
		// A RoundTripper wrapper cannot be cloned. Use net/http's standard pool and proxy settings.
		wire = &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true,
			MaxIdleConns: 100, IdleConnTimeout: 90 * time.Second, ExpectContinueTimeout: time.Second}
	}
	wire.DialContext = dialer.DialContext
	wire.TLSHandshakeTimeout = dialer.Timeout
	return wire
}
