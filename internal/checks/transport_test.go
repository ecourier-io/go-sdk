package ecourier_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/ecourier-io/go-sdk"
)

func localClient(t *testing.T, handler http.HandlerFunc, timeout time.Duration) *sdk.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	opts := sdk.ClientOptions{BaseURL: server.URL}
	if timeout != 0 {
		opts.RequestTimeout = &timeout
	}
	return checked(sdk.NewClient("local-credential", &opts))
}

func success(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }
func TestUserAgent(t *testing.T) {
	var header string
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) { header = r.UserAgent(); w.WriteHeader(204) }, 0)
	checked(c.Request(t.Context(), "GET", "/", nil)).Body.Close()
	systems := map[string]string{"windows": "Windows", "linux": "Linux", "darwin": "Darwin",
		"ios": "Darwin", "android": "Linux",
		"openbsd": "BSD", "freebsd": "BSD", "netbsd": "BSD", "dragonfly": "BSD",
		"solaris": "Solaris", "illumos": "Solaris"}
	family := systems[runtime.GOOS]
	if family == "" {
		family = "Unknown"
	}
	// This module replaces the SDK with the local checkout, even at a release tag.
	want := fmt.Sprintf("ecourier-go-sdk/0.0.0 (Go %s; %s) go-http-client",
		strings.TrimPrefix(runtime.Version(), "go"), family)
	if header != want {
		t.Fatalf("got %q, want %q", header, want)
	}
}

func TestHTTPBaseURL(t *testing.T) {
	allowed := []string{"localhost", "local.localhost", "127.0.0.1", "127.255.255.255", "[::1]"}
	refused := []string{"localhost.example.com", "127.0.0.1.example.com", "example.com",
		"127.0.0.0", "192.0.2.1", "[::2]"}
	for _, host := range allowed {
		t.Run(host, func(t *testing.T) {
			if _, err := sdk.NewClient("local", &sdk.ClientOptions{BaseURL: "http://" + host}); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, host := range refused {
		t.Run(host, func(t *testing.T) {
			_, err := sdk.NewClient("local", &sdk.ClientOptions{BaseURL: "http://" + host})
			if !errors.Is(err, sdk.ErrInvalidArgument) {
				t.Fatal(err)
			}
		})
	}
}

func TestInvalidClientOptions(t *testing.T) {
	for name, opts := range map[string]*sdk.ClientOptions{
		"empty key": nil, "connect zero": {ConnectTimeout: new(time.Duration(0))},
		"connect negative": {ConnectTimeout: new(-time.Second)},
		"request zero":     {RequestTimeout: new(time.Duration(0))},
		"request negative": {RequestTimeout: new(-time.Second)},
	} {
		t.Run(name, func(t *testing.T) {
			key := "local"
			if opts == nil {
				key = ""
			}
			_, err := sdk.NewClient(key, opts)
			if !errors.Is(err, sdk.ErrInvalidArgument) {
				t.Fatal(err)
			}
		})
	}
}

func TestConcurrentClient(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.URL.Path) }, 0)
	var group sync.WaitGroup
	for i := range 12 {
		group.Go(func() {
			path := fmt.Sprintf("/item/%d", i)
			resp, err := c.Request(t.Context(), "GET", path, nil)
			if err != nil {
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil || string(data) != path {
				t.Errorf("%s: %q, %v", path, data, err)
			}
		})
	}
	group.Wait()
}

func TestValidationFieldsDefaultEmpty(t *testing.T) {
	for _, body := range []string{`{}`, `{"errors":false}`} {
		t.Run(body, func(t *testing.T) {
			c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(422)
				fmt.Fprint(w, body)
			}, 0)
			_, err := c.Companies.Find(t.Context(), "company")
			v, ok := errors.AsType[*sdk.ValidationError](err)
			if !ok || v.Errors == nil || len(v.Errors) != 0 {
				t.Fatal(err)
			}
		})
	}
}

func TestRequestTimeout(t *testing.T) {
	for _, phase := range []string{"before headers", "success body", "error body"} {
		t.Run(phase, func(t *testing.T) {
			c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
				if phase != "before headers" {
					if phase == "error body" {
						w.WriteHeader(404)
					}
					fmt.Fprint(w, "{")
					http.NewResponseController(w).Flush()
				}
				<-r.Context().Done()
			}, 75*time.Millisecond)
			_, err := c.Companies.Find(t.Context(), "company")
			if _, ok := errors.AsType[*sdk.NetworkError](err); !ok || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(err)
			}
		})
	}
}

func TestNetworkDiagnostics(t *testing.T) {
	l := checked(net.Listen("tcp", "127.0.0.1:0"))
	addr := l.Addr().String()
	l.Close()
	c := checked(sdk.NewClient("local", &sdk.ClientOptions{BaseURL: "http://" + addr}))
	_, refused := c.Companies.Find(t.Context(), "company")
	slow := localClient(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 50*time.Millisecond)
	_, timeout := slow.Companies.Find(t.Context(), "company")
	if refused == nil || timeout == nil || refused.Error() == timeout.Error() ||
		!strings.Contains(timeout.Error(), "timed out") {
		t.Fatalf("refused %v, timeout %v", refused, timeout)
	}
}

func TestMalformedHTTP(t *testing.T) {
	for name, reply := range map[string]string{"invalid status": "invalid\r\n\r\n",
		"oversized headers": "HTTP/1.1 200 OK\r\nX-Long: " + strings.Repeat("x", 11<<20) + "\r\n\r\n"} {
		t.Run(name, func(t *testing.T) {
			c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
				conn, _, err := http.NewResponseController(w).Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				defer conn.Close()
				// The client may close while the oversized header is being written.
				io.WriteString(conn, reply)
			}, 0)
			_, err := c.Companies.Find(t.Context(), "company")
			n, ok := errors.AsType[*sdk.NetworkError](err)
			if !ok || errors.Unwrap(n) == nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMalformedJSONCause(t *testing.T) {
	body := `{"private": customer-content}`
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, body) }, 0)
	_, err := c.Companies.Find(t.Context(), "company")
	unexpected := checkedError[*sdk.UnexpectedResponseError](t, err)
	cause := checkedError[*json.SyntaxError](t, err)
	if cause.Offset != int64(strings.Index(body, "customer")+1) {
		t.Fatalf("offset %d", cause.Offset)
	}
	for _, s := range []string{fmt.Sprintf("%+v", err), cause.Error()} {
		if strings.Contains(s, "customer") || strings.Contains(s, "'c'") {
			t.Fatal(s)
		}
	}
	if string(checked(io.ReadAll(unexpected.Response.Body))) != body {
		t.Fatal("original response changed")
	}
}

func checkedError[T error](t *testing.T, err error) T {
	t.Helper()
	v, ok := errors.AsType[T](err)
	if !ok {
		t.Fatalf("unexpected error %T: %v", err, err)
	}
	return v
}

func TestDepthLimit(t *testing.T) {
	body := `{"value":` + strings.Repeat("[", 11000) + "0" + strings.Repeat("]", 11000) + "}"
	for _, kind := range []string{"response", "webhook", "error"} {
		t.Run(kind, func(t *testing.T) {
			if kind == "webhook" {
				_, err := sdk.ParseWebhookEvent([]byte(body))
				if !errors.Is(err, sdk.ErrInvalidArgument) {
					t.Fatal(err)
				}
				return
			}
			c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
				if kind == "error" {
					w.WriteHeader(400)
				}
				fmt.Fprint(w, body)
			}, 0)
			_, err := c.Companies.Find(t.Context(), "company")
			if kind == "error" {
				if e := checkedError[*sdk.BadRequestError](t, err); e.Message != "Request failed with status 400." {
					t.Fatal(e)
				}
			} else {
				checkedError[*sdk.UnexpectedResponseError](t, err)
			}
		})
	}
}

func TestStreamReturnsBeforeBody(t *testing.T) {
	release := make(chan struct{})
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.NewResponseController(w).Flush()
		select {
		case <-release:
			fmt.Fprint(w, "download")
		case <-r.Context().Done():
		}
	}, time.Second)
	s := checked(c.Documents.ContentAsXML(t.Context(), "doc"))
	defer s.Close()
	close(release)
	if string(checked(io.ReadAll(s))) != "download" {
		t.Fatal("incomplete stream")
	}
}

func TestStreamMayOutlastDeadline(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		for range 12 {
			fmt.Fprint(w, "x")
			http.NewResponseController(w).Flush()
			time.Sleep(20 * time.Millisecond)
		}
	}, 120*time.Millisecond)
	s := checked(c.Documents.ContentAsXML(t.Context(), "doc"))
	defer s.Close()
	if len(checked(io.ReadAll(s))) != 12 {
		t.Fatal("incomplete stream")
	}
}

func TestStalledStream(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.NewResponseController(w).Flush()
		<-r.Context().Done()
	}, 75*time.Millisecond)
	s := checked(c.Documents.ContentAsXML(t.Context(), "doc"))
	defer s.Close()
	if _, err := io.ReadAll(s); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestConnectionReuse(t *testing.T) {
	var connections atomic.Int32
	s := httptest.NewUnstartedServer(http.HandlerFunc(success))
	s.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	s.Start()
	defer s.Close()
	c := checked(sdk.NewClient("local", &sdk.ClientOptions{BaseURL: s.URL}))
	for range 5 {
		checked(c.Request(t.Context(), "GET", "/", nil)).Body.Close()
	}
	if connections.Load() >= 5 {
		t.Fatal("connection not reused")
	}
}

func TestNetworkErrorLogging(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) { disconnect(w) }, 0)
	_, err := c.Companies.Find(t.Context(), "company")
	n := checkedError[*sdk.NetworkError](t, err)
	var out bytes.Buffer
	log.New(&out, "", 0).Print(n)
	if !strings.Contains(out.String(), fmt.Sprintf("%T", errors.Unwrap(n))) {
		t.Fatalf("log: %s", out.String())
	}
}

func TestSecretStringForms(t *testing.T) {
	c := checked(sdk.NewClient("private-credential", nil))
	for _, verb := range []string{"%v", "%+v"} {
		t.Run(verb, func(t *testing.T) {
			if strings.Contains(fmt.Sprintf(verb, c), "private-credential") {
				t.Fatal("credential in client string")
			}
		})
	}
}

func TestRateLimitBounds(t *testing.T) {
	unixEpochDistance := int64(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
	bounds := map[string]int64{"Retry-After": math.MaxInt, "X-RateLimit-Limit": math.MaxInt,
		"X-RateLimit-Remaining": math.MaxInt,
		"X-RateLimit-Reset":     math.MaxInt64 + unixEpochDistance}
	for header, maxValue := range bounds {
		for _, over := range []bool{false, true} {
			t.Run(header+strconv.FormatBool(over), func(t *testing.T) { checkBound(t, header, maxValue, over) })
		}
	}
}

func checkBound(t *testing.T, header string, maxValue int64, over bool) {
	n := big.NewInt(maxValue)
	if over {
		n.Add(n, big.NewInt(1))
	}
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		for _, key := range []string{"Retry-After", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"} {
			w.Header().Set(key, "9")
		}
		w.Header().Set(header, n.String())
		w.WriteHeader(429)
	}, 0)
	_, err := c.Companies.Find(t.Context(), "company")
	rate := checkedError[*sdk.RateLimitExceededError](t, err)
	if rate.Response.Header.Get(header) != n.String() {
		t.Fatal("lost original header")
	}
	got := map[string]*int{"Retry-After": rate.RetryAfter, "X-RateLimit-Limit": rate.Limit,
		"X-RateLimit-Remaining": rate.Remaining}
	for key, ptr := range got {
		checkNumber(t, key == header, maxValue, over, ptr)
	}
	checkReset(t, rate, header, maxValue, over)
}

func checkReset(t *testing.T, rate *sdk.RateLimitExceededError, header string, maxValue int64, over bool) {
	if header == "X-RateLimit-Reset" {
		if over != (rate.ResetsAt == nil) {
			t.Fatal(rate.ResetsAt)
		}
		if !over && rate.ResetsAt.Unix() != maxValue {
			t.Fatal(rate.ResetsAt)
		}
	} else if rate.ResetsAt == nil || rate.ResetsAt.Unix() != 9 {
		t.Fatal(rate.ResetsAt)
	}
}

func checkNumber(t *testing.T, selected bool, maxValue int64, over bool, ptr *int) {
	if selected && over {
		if ptr != nil {
			t.Fatal(*ptr)
		}
		return
	}
	want := int64(9)
	if selected {
		want = maxValue
	}
	if ptr == nil || int64(*ptr) != want {
		t.Fatal(ptr)
	}
}
