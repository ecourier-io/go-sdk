package ecourier_test

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdk "github.com/ecourier-io/go-sdk"
	"github.com/ecourier-io/go-sdk/internal/clientconfig"
)

type forwardingTransport struct{ http.RoundTripper }

func TestPageMetadataCause(t *testing.T) {
	const body = `{"data":[],"meta":[]}`
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, body)
	}, 0)
	_, err := client.Companies.List(t.Context(), nil).Page(t.Context(), 1)
	field := checkedError[*sdk.InvalidResponseFieldError](t, err)
	parent := checkedError[*sdk.UnexpectedResponseError](t, err)
	cause := checkedError[*json.UnmarshalTypeError](t, err)
	if field.DataClass != "Page" || field.Field != "meta" || field.Err != cause || parent.Err != cause {
		t.Fatal("lost the metadata field or parser cause")
	}
	defer field.Response.Body.Close()
	if cause.Offset != 1 || string(checked(io.ReadAll(field.Response.Body))) != body {
		t.Fatal("lost the metadata offset or original page")
	}
}

func TestPaginatorContexts(t *testing.T) {
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"data":[],"meta":{"last_page":1,"current_page":1,"per_page":25,"total":0}}`)
	}, 0)
	ctx, cancel := context.WithCancel(t.Context())
	pages := client.Companies.List(ctx, nil)
	cancel()
	if _, err := pages.Page(t.Context(), 1); err != nil {
		t.Fatalf("Page inherited a canceled List context: %v", err)
	}
	for _, err := range pages.Items() {
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Items returned %v, want context.Canceled", err)
		}
		return
	}
	t.Fatal("Items ignored the canceled List context")
}

func TestWrappedDefaultRetainsIdlePoolLimits(t *testing.T) {
	original := http.DefaultTransport
	standard := original.(*http.Transport)
	http.DefaultTransport = forwardingTransport{original}
	t.Cleanup(func() { http.DefaultTransport = original })
	// Inspect the SDK's pool settings to avoid waiting 90 seconds for expiry on every test run.
	wire := clientconfig.HTTPTransport(&net.Dialer{Timeout: time.Second})
	if wire.IdleConnTimeout != standard.IdleConnTimeout || wire.MaxIdleConns != standard.MaxIdleConns {
		t.Fatalf("idle timeout %v, max idle connections %d", wire.IdleConnTimeout, wire.MaxIdleConns)
	}
}

func TestConnectTimeoutCoversTLS(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewUnstartedServer(http.HandlerFunc(success))
	server.TLS = &tls.Config{GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
		<-release
		return nil, nil
	}}
	server.StartTLS()
	defer server.Close()
	defer close(release)

	client := checked(sdk.NewClient("local", &sdk.ClientOptions{BaseURL: server.URL,
		ConnectTimeout: new(80 * time.Millisecond), RequestTimeout: new(3 * time.Second)}))
	start := time.Now()
	_, err := client.Request(t.Context(), "GET", "/", nil)
	elapsed := time.Since(start)
	failure := checkedError[*sdk.NetworkError](t, err)
	var timeout net.Error
	if !errors.As(failure, &timeout) || !timeout.Timeout() || elapsed > time.Second {
		t.Fatalf("TLS handshake returned %v after %v", err, elapsed)
	}
}

func TestConnectTimeoutEndsWhenConnectionIsReady(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(250 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client := checked(sdk.NewClient("local", &sdk.ClientOptions{BaseURL: server.URL,
		ConnectTimeout: new(50 * time.Millisecond), RequestTimeout: new(3 * time.Second)}))
	response := checked(client.Request(t.Context(), "GET", "/", nil))
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatal(response.Status)
	}
}

func TestBaseWithEmptyQueryPreservesResourcePath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.URL.RequestURI())
	}))
	defer server.Close()
	client := checked(sdk.NewClient("local", &sdk.ClientOptions{BaseURL: server.URL + "/v1?"}))
	response := checked(client.Request(t.Context(), "GET", "/orders?page=2", nil))
	defer response.Body.Close()
	if got := string(checked(io.ReadAll(response.Body))); got != "/v1/orders?page=2" {
		t.Fatal(got)
	}
}

func TestMalformedLocationRetainsRedirectResponse(t *testing.T) {
	const body = `{"message":"moved"}`
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "/moved%")
		w.WriteHeader(http.StatusFound)
		io.WriteString(w, body)
	}, 0)
	_, err := client.Request(t.Context(), "GET", "/original", nil)
	status := checkedError[*sdk.Error](t, err)
	resp := status.Response
	defer resp.Body.Close()
	if status.Status != 302 || status.Message != "moved" || resp.Header.Get("Location") != "/moved%" {
		t.Fatalf("status %d, message %q, location %q", status.Status, status.Message, resp.Header.Get("Location"))
	}
	if resp.Request == nil || resp.Request.URL.Path != "/original" || string(checked(io.ReadAll(resp.Body))) != body {
		t.Fatal("redirect lost its request or original body")
	}
}

func TestEscapedTimestampInResponse(t *testing.T) {
	const item = `{"id":"id","status":"sent","channel":"net","direction":"send","type":"invoice",` +
		`"ubl":{"id":null,"uuid":null},"web_url":"url","created_at":"2026-01-02\u005403:04:05.123456789Z"}`
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"data":[`+item+`],"meta":{"last_page":1,"current_page":1,"per_page":25,"total":1}}`)
	}, 0)
	page := checked(client.Documents.List(t.Context(), nil).Page(t.Context(), 1))
	if len(page.Items) != 1 || page.Items[0].CreatedAt.Format(time.RFC3339Nano) != "2026-01-02T03:04:05.123456789Z" {
		t.Fatal(page)
	}
}

func TestEscapedTimestampInWebhook(t *testing.T) {
	const envelope = `{"event":"EVENT","event_id":"id","occurred_at":"2026-01-02\u005403:04:05.123456789Z",` +
		`"version":2,"team_id":"team","mode":"test","company_id":"company","payload":{"document":{}}}`
	for _, name := range []string{"Document.Send.Created", "Future"} {
		t.Run(name, func(t *testing.T) {
			event := checked(sdk.ParseWebhookEvent([]byte(strings.Replace(envelope, "EVENT", name, 1))))
			var stamp time.Time
			switch value := event.(type) {
			case *sdk.DocumentWebhook:
				stamp = value.OccurredAt
			case *sdk.UnknownWebhook:
				stamp = value.OccurredAt
			default:
				t.Fatalf("unexpected event %T", event)
			}
			if stamp.Format(time.RFC3339Nano) != "2026-01-02T03:04:05.123456789Z" {
				t.Fatal(stamp)
			}
		})
	}
}
