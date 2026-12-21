package ecourier

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/ecourier-io/go-sdk/internal/clientconfig"
)

const defaultURL = "https://api.ecourier.io/v1"

var sdkVersion = installedVersion()

func installedVersion() string {
	const modulePath = "github.com/ecourier-io/go-sdk"
	const development = "0.0.0"
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return development
	}
	for _, dependency := range info.Deps {
		if dependency.Path != modulePath {
			continue
		}
		// With a replace directive the requested version can differ from the code in use.
		if dependency.Replace != nil {
			dependency = dependency.Replace
		}
		version, tagged := strings.CutPrefix(dependency.Version, "v")
		if dependency.Path == modulePath && tagged && version != "" {
			return version
		}
		break
	}
	return development
}

type transport struct {
	wire           *http.Transport
	connectTimeout time.Duration
	root           string
	key            string
	timeout        time.Duration
}

func newTransport(key string, options *ClientOptions) (*transport, error) {
	if options == nil {
		options = &ClientOptions{}
	}
	// HTTP trims surrounding whitespace, which would defeat exact redaction of an echoed token.
	if key == "" || strings.Trim(key, " \t") != key || !headerValue(key) {
		return nil, invalid("apiKey")
	}
	root, err := apiRoot(options.BaseURL)
	if err != nil {
		return nil, err
	}
	dialer, timeout := clientconfig.Timeouts(options.ConnectTimeout, options.RequestTimeout)
	if dialer.Timeout <= 0 {
		return nil, invalid("ConnectTimeout")
	}
	if timeout <= 0 {
		return nil, invalid("RequestTimeout")
	}
	wire := clientconfig.HTTPTransport(dialer)
	return &transport{wire: wire, root: root, key: key, timeout: timeout, connectTimeout: dialer.Timeout}, nil
}

func apiRoot(value string) (string, error) {
	if value == "" {
		return defaultURL, nil
	}
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", invalid("BaseURL")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback(u.Hostname())) {
		return "", invalid("BaseURL")
	}
	// An empty query on the root must not turn an appended endpoint into query text.
	u.ForceQuery = false
	return strings.TrimRight(u.String(), "/"), nil
}

func loopback(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback() && host != "127.0.0.0"
}

func osFamily(platform string) string {
	switch platform {
	case "linux", "android":
		return "Linux"
	case "darwin", "ios":
		return "Darwin"
	case "windows":
		return "Windows"
	case "freebsd", "openbsd", "netbsd", "dragonfly":
		return "BSD"
	case "solaris", "illumos":
		return "Solaris"
	default:
		return "Unknown"
	}
}

func userAgent() string {
	return fmt.Sprintf("ecourier-go-sdk/%s (Go %s; %s) go-http-client", sdkVersion,
		strings.TrimPrefix(runtime.Version(), "go"), osFamily(runtime.GOOS))
}

func networkError(err error) error {
	message := fmt.Sprintf("network request failed (%T)", err)
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() || errors.Is(err, context.DeadlineExceeded) {
		message = fmt.Sprintf("network request timed out (%T)", err)
	}
	return &NetworkError{Message: message, Err: err}
}

type requestOptions struct {
	query       url.Values
	headers     map[string]string
	body        []byte
	contentType string
}

type exchangeResponse struct {
	response *http.Response
	body     []byte
}

func rawResponse(reply *exchangeResponse, err error) (*http.Response, error) {
	if err != nil {
		return nil, err
	}
	return reply.response, nil
}

func (t *transport) send(ctx context.Context, method, path string,
	options requestOptions, stream bool) (*exchangeResponse, error) {
	if ctx == nil {
		return nil, invalid("ctx")
	}
	req, err := t.request(ctx, method, path, options)
	if err != nil {
		return nil, err
	}
	return t.exchange(req, stream)
}

func (t *transport) exchange(req *http.Request, stream bool) (*exchangeResponse, error) {
	ctx, cancel := context.WithCancelCause(req.Context())
	// Stop the deadline at headers only for bodies owned by the caller.
	timer := time.AfterFunc(t.timeout, func() { cancel(context.DeadlineExceeded) })
	resp, err := t.roundTrip(ctx, req, cancel)
	if err != nil {
		timer.Stop()
		cancel(nil)
		return nil, networkError(err)
	}
	if stream && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if !timer.Stop() {
			resp.Body.Close()
			cancel(nil)
			return nil, networkError(context.DeadlineExceeded)
		}
		resp.Body = &ownedBody{ReadCloser: resp.Body, cancel: cancel, timeout: t.timeout}
		return &exchangeResponse{response: resp}, nil
	}
	defer timer.Stop()
	defer cancel(nil)
	body, err := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	if err != nil {
		return nil, networkError(err)
	}
	if closeErr != nil {
		return nil, networkError(closeErr)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp, body, t.key)
	}
	return &exchangeResponse{response: resp, body: body}, nil
}

// Bound the entire wait for a usable connection, including TCP, proxy negotiation and TLS.
// GotConn ends this deadline before the server starts preparing its response.
func (t *transport) roundTrip(ctx context.Context, req *http.Request,
	cancel context.CancelCauseFunc) (*http.Response, error) {
	timer := time.AfterFunc(t.connectTimeout, func() { cancel(context.DeadlineExceeded) })
	defer timer.Stop()
	trace := &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { timer.Stop() }}
	// RoundTrip returns the first response without parsing or following its Location.
	return t.wire.RoundTrip(req.WithContext(httptrace.WithClientTrace(ctx, trace)))
}

type ownedBody struct {
	io.ReadCloser
	cancel  context.CancelCauseFunc
	timeout time.Duration
}

// Time the wait for each read independently of time spent processing earlier bytes.
func (b *ownedBody) Read(p []byte) (int, error) {
	timer := time.AfterFunc(b.timeout, func() { b.cancel(context.DeadlineExceeded) })
	n, err := b.ReadCloser.Read(p)
	if !timer.Stop() && err == nil {
		return n, context.DeadlineExceeded
	}
	return n, err
}

func (b *ownedBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel(nil)
	return err
}

func (t *transport) request(ctx context.Context, method, path string, o requestOptions) (*http.Request, error) {
	if !token(method) {
		return nil, invalid("method")
	}
	target, err := requestURL(t.root, path, o.query)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(o.body))
	if err != nil {
		return nil, invalid("path")
	}
	preventReplay(req)
	if o.contentType != "" {
		req.Header.Set("Content-Type", o.contentType)
	}
	if err = addHeaders(req.Header, o.headers); err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+t.key)
	req.Header.Set("User-Agent", userAgent())
	return req, nil
}

func token(value string) bool {
	if value == "" {
		return false
	}
	for _, c := range value {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			strings.ContainsRune("!#$%&'*+-.^_\x60|~", c)) {
			return false
		}
	}
	return true
}

func headerValue(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < 32 && value[i] != '\t' || value[i] == 127 {
			return false
		}
	}
	return true
}

func addHeaders(dst http.Header, headers map[string]string) error {
	for k, v := range headers {
		if !token(k) || !headerValue(v) {
			return invalid("Headers")
		}
		switch strings.ToLower(k) {
		case "authorization", "host", "user-agent":
			continue
		}
		dst.Set(k, v)
	}
	return nil
}

func (t *transport) prepareRequest(options *RequestOptions) (requestOptions, error) {
	if options == nil {
		return requestOptions{}, nil
	}
	prepared := requestOptions{query: options.Query, headers: options.Headers, body: options.Body}
	if options.JSON == nil {
		return prepared, nil
	}
	if options.Body != nil {
		return requestOptions{}, invalid("JSON and Body")
	}
	if err := checkJSON(options.JSON, t.key); err != nil {
		return requestOptions{}, err
	}
	prepared.body = options.JSON
	prepared.contentType = "application/json"
	return prepared, nil
}

func requestURL(root, path string, query url.Values) (string, error) {
	part, err := url.Parse(path)
	if err != nil || part.IsAbs() || part.Host != "" || part.Fragment != "" {
		return "", invalid("path")
	}
	if !withinRoot(part.Path) {
		return "", invalid("path")
	}
	target := root + "/" + strings.TrimLeft(part.EscapedPath(), "/")
	extra := query.Encode()
	if extra != "" && part.RawQuery != "" {
		extra = "&" + extra
	}
	if q := part.RawQuery + extra; q != "" {
		target += "?" + q
	}
	return target, nil
}

func withinRoot(path string) bool {
	depth := 0
	for part := range strings.SplitSeq(path, "/") {
		switch part {
		case "", ".":
		case "..":
			depth--
		default:
			depth++
		}
		if depth < 0 {
			return false
		}
	}
	return true
}

func segment(value, name string) (string, error) {
	switch value {
	case "", ".", "..":
		return "", invalid(name)
	}
	return url.PathEscape(value), nil
}

func preventReplay(req *http.Request) {
	if req.Method == "GET" || req.Method == "HEAD" {
		return
	}
	// A rewindable body or an idempotency header can cause net/http to replay a submission on a reused connection.
	req.GetBody = nil
	if req.Body == nil || req.Body == http.NoBody {
		// A one-shot empty reader still sends zero bytes, including for a caller-supplied idempotency header.
		req.Body = io.NopCloser(bytes.NewReader(nil))
	}
}
