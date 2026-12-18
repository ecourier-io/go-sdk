package ecourier_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/ecourier-io/go-sdk"
	"github.com/ecourier-io/go-sdk/internal/clientconfig"
)

func TestDefaultEndpoint(t *testing.T) {
	// Capture the request before dialing so even a changed endpoint cannot send traffic.
	original := http.DefaultTransport
	probe := original.(*http.Transport).Clone()
	var got string
	probe.Proxy = func(r *http.Request) (*url.URL, error) { got = r.URL.String(); return nil, errors.New("captured") }
	http.DefaultTransport = probe
	defer func() { http.DefaultTransport = original }()
	c := checked(sdk.NewClient("local", nil))
	_, err := c.Companies.Get(t.Context(), "identifier")
	if err == nil || got != "https://api.ecourier.io/v1/companies/identifier" {
		t.Fatal(got, err)
	}
}

func TestOpenEnums(t *testing.T) {
	for _, value := range []string{"", "FutureChannel"} {
		if string(sdk.Channel(value)) != value {
			t.Fatal("enum value changed")
		}
	}
}

func TestNilArguments(t *testing.T) {
	var requests atomic.Int32
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) { requests.Add(1); w.WriteHeader(204) }, 0)
	_, err := c.Documents.SendXML(t.Context(), nil, "n", "s", "a", "s", "b", nil)
	if !errors.Is(err, sdk.ErrInvalidArgument) {
		t.Fatal(err)
	}
	//lint:ignore SA1012 Exercise the public nil-context rejection before sending.
	_, err = c.Request(nil, "GET", "/", nil)
	if !errors.Is(err, sdk.ErrInvalidArgument) || requests.Load() != 0 {
		t.Fatal(err)
	}
}

func TestHeaderByteRejected(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected request")
		w.WriteHeader(204)
	}, 0)
	_, err := c.Request(t.Context(), "GET", "/",
		&sdk.RequestOptions{Headers: map[string]string{"X-Name": "x\x7f"}})
	if !errors.Is(err, sdk.ErrInvalidArgument) {
		t.Fatal(err)
	}
}

func TestAPIKeyWhitespace(t *testing.T) {
	const key = "test-credential"
	for _, padded := range []string{" " + key, key + " ", "\t" + key, key + "\t", " ", "\t"} {
		client, err := sdk.NewClient(padded, nil)
		if client != nil || !errors.Is(err, sdk.ErrInvalidArgument) || strings.Contains(err.Error(), key) {
			t.Fatal("expected a safe argument error for a padded key")
		}
	}
}

func TestIdempotencyKeyWhitespace(t *testing.T) {
	const quoted = "\" job,7 \""
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Idempotency-Key"); got != quoted {
			t.Errorf("unexpected idempotency key %q", got)
		}
		fmt.Fprint(w, "{\"id\":\"sent\"}")
	}, 0)
	sendJSON := func(key string) error {
		_, err := c.Documents.SendJSON(t.Context(), "Peppol", sdk.InvoiceDocumentData{},
			&sdk.DocumentsSendJSONOptions{IdempotencyKey: &key})
		return err
	}
	sendXML := func(key string) error {
		_, err := c.Documents.SendXML(t.Context(), []byte("xml"), "Peppol", "GLN", "1", "GLN", "2",
			&sdk.DocumentsSendXMLOptions{IdempotencyKey: &key})
		return err
	}
	for _, send := range []func(string) error{sendJSON, sendXML} {
		for _, key := range []string{" job", "job ", "\tjob", "job\t"} {
			if err := send(key); !errors.Is(err, sdk.ErrInvalidArgument) {
				t.Fatalf("expected invalid argument for %q, got %v", key, err)
			}
		}
		if err := send(quoted); err != nil {
			t.Fatal(err)
		}
	}
}

func TestXMLRoutingArgumentNames(t *testing.T) {
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("invalid header reached the server")
		w.WriteHeader(204)
	}, 0)
	for index, name := range []string{"channel", "senderScheme", "senderID", "recipientScheme", "recipientID",
		"idempotencyKey"} {
		t.Run(name, func(t *testing.T) {
			values := []string{"Peppol", "GLN", "sender", "GLN", "recipient", "key"}
			values[index] = "private\n"
			_, err := client.Documents.SendXML(t.Context(), []byte("xml"), sdk.Channel(values[0]),
				sdk.IdentifierScheme(values[1]), values[2], sdk.IdentifierScheme(values[3]), values[4],
				&sdk.DocumentsSendXMLOptions{IdempotencyKey: &values[5]})
			if !errors.Is(err, sdk.ErrInvalidArgument) || !strings.HasSuffix(err.Error(), ": "+name) ||
				strings.Contains(err.Error(), "private") {
				t.Fatal(err)
			}
		})
	}
}

func TestHostHeader(t *testing.T) {
	var host string
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) { host = r.Host; w.WriteHeader(204) }, 0)
	resp := checked(c.Request(t.Context(), "GET", "/",
		&sdk.RequestOptions{Headers: map[string]string{"hOsT": "wrong.example"}}))
	resp.Body.Close()
	if host != resp.Request.URL.Host || host == "wrong.example" {
		t.Fatal(host)
	}
}

func TestArgumentRedaction(t *testing.T) {
	const secret = "private-content"
	c := localClient(t, success, 0)
	for label, invoke := range map[string]func() error{
		"key": func() error { _, err := sdk.NewClient(secret+"\n", nil); return err },
		"url": func() error {
			_, err := sdk.NewClient("local", &sdk.ClientOptions{BaseURL: "http://" + secret})
			return err
		},
		"path": func() error { _, err := c.Request(t.Context(), "GET", "/../"+secret, nil); return err },
		"header": func() error {
			_, err := c.Request(t.Context(), "GET", "/",
				&sdk.RequestOptions{Headers: map[string]string{"X": secret + "\n"}})
			return err
		},
	} {
		t.Run(label, func(t *testing.T) {
			err := invoke()
			if !errors.Is(err, sdk.ErrInvalidArgument) || strings.Contains(err.Error(), secret) {
				t.Fatal(err)
			}
		})
	}
}

func TestRawJSONUnicode(t *testing.T) {
	for name, tc := range map[string]struct{ raw, path string }{
		"top": {`"\udc00"`, "JSON"}, "nested": {`{"lines":[{"name":"\ud800"}]}`, "JSON.lines[0].name"},
		"key": {`{"child":{"\ud800":1}}`, "JSON.child key"}, "bad bytes": {"\"\xff\"", "JSON"},
	} {
		t.Run(name, func(t *testing.T) {
			c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
				t.Error("unexpected request")
				w.WriteHeader(204)
			}, 0)
			_, err := c.Request(t.Context(), "POST", "/", &sdk.RequestOptions{JSON: json.RawMessage(tc.raw)})
			if !errors.Is(err, sdk.ErrInvalidArgument) || !strings.Contains(err.Error(), tc.path) {
				t.Fatal(err)
			}
		})
	}
	t.Run("valid", func(t *testing.T) {
		const raw = `["\ud83c\udf31","�"]`
		c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
			if string(checked(io.ReadAll(r.Body))) != raw {
				t.Error("changed body")
			}
			w.WriteHeader(204)
		}, 0)
		checked(c.Request(t.Context(), "POST", "/", &sdk.RequestOptions{JSON: json.RawMessage(raw)})).Body.Close()
	})
}

func TestJSONPathRedaction(t *testing.T) {
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("invalid JSON reached the server")
		w.WriteHeader(204)
	}, 0)
	for name, tc := range map[string]struct{ raw, path string }{
		"value": {`{"local-credential":"\ud800"}`, "JSON.[redacted]"},
		"key":   {`{"pre-local-\u0063redential-post":[{"\ud800":1}]}`, "JSON.pre-[redacted]-post[0] key"},
		"later": {`{"ok":1e500,"items":[null,{"local-credential": "\udc00"}]}`, "JSON.items[1].[redacted]"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := client.Request(t.Context(), "POST", "/", &sdk.RequestOptions{JSON: json.RawMessage(tc.raw)})
			if !errors.Is(err, sdk.ErrInvalidArgument) || !strings.HasSuffix(err.Error(), tc.path) {
				t.Fatal("missing redacted JSON path")
			}
			checkSecret(err, "local-credential")
		})
	}
}

func TestDeepCustomJSON(t *testing.T) {
	const depth = 2000
	// Force inspection of escaped strings even for an otherwise valid UTF-8 body.
	raw := strings.Repeat("[", depth) + `{"text":"\ud83c\udf31","number":1e500}` + strings.Repeat("]", depth)
	client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		if string(checked(io.ReadAll(r.Body))) != raw {
			t.Error("changed nested JSON")
		}
		w.WriteHeader(204)
	}, 0)
	options := &sdk.RequestOptions{JSON: json.RawMessage(raw)}
	allocations := testing.AllocsPerRun(3, func() {
		checked(client.Request(t.Context(), "POST", "/", options)).Body.Close()
	})
	// Allow for the loopback exchange but catch a fresh subtree copy at every level.
	if allocations >= depth {
		t.Fatalf("%.0f allocations for %d nested arrays", allocations, depth)
	}
}

func TestSignerTextBothEncodings(t *testing.T) {
	for _, format := range []string{"json", "multipart"} {
		for _, valid := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/%t", format, valid), func(t *testing.T) { signerText(t, format, valid) })
		}
	}
}

func signerText(t *testing.T, format string, valid bool) {
	value := "𐐷�"
	if !valid {
		value = "sensitive\xff"
	}
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !valid {
			t.Error("invalid text reached server")
		}
		actual := ""
		if format == "json" {
			var company struct {
				Signer struct {
					FirstName string `json:"first_name"`
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&company); err != nil {
				t.Error(err)
			}
			actual = company.Signer.FirstName
		} else {
			actual = r.FormValue("signer[first_name]")
		}
		if actual != value {
			t.Errorf("got %q", actual)
		}
		w.WriteHeader(422)
	}, 0)
	signer := sdk.CompanyAuthorisationSignerData{FirstName: value}
	path := "company.Signer.FirstName"
	var err error
	if format == "json" {
		_, err = c.Companies.Create(t.Context(), sdk.CreateCompanyData{
			Signer: sdk.Value(signer)})
	} else {
		path = "data.Signer.FirstName"
		_, err = c.Companies.SubmitAuthorisationPDF(t.Context(), "c", sdk.SubmitAuthorisationPDFData{
			PDF: []byte("pdf"), Signer: signer})
	}
	checkSignerError(t, valid, path, err)
}

func checkSignerError(t *testing.T, valid bool, path string, err error) {
	if !valid && (!errors.Is(err, sdk.ErrInvalidArgument) || !strings.Contains(err.Error(), path)) {
		t.Fatal(err)
	}
	if valid {
		checkedError[*sdk.ValidationError](t, err)
	}
}

func TestNestedArgumentPath(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected request")
		w.WriteHeader(204)
	}, 0)
	doc := sdk.InvoiceDocumentData{Lines: []sdk.InvoiceLineData{{Quantity: sdk.Value("private\xff")}}}
	_, err := c.Documents.SendJSON(t.Context(), "n", doc, nil)
	if !errors.Is(err, sdk.ErrInvalidArgument) || !strings.Contains(err.Error(), "document.Lines[0].Quantity") {
		t.Fatal(err)
	}
	if strings.Contains(err.Error(), "private") {
		t.Fatal(err)
	}
}

func TestOldWebhookFieldValues(t *testing.T) {
	body := []byte(`{"event":"Document.Send.Created","event_id":"e","payload":{"document":{}}}`)
	event := checked(sdk.ParseWebhookEvent(body))
	d := event.(*sdk.DocumentWebhook).Document
	if d.Company != nil || d.WebURL != "" || !d.CreatedAt.IsZero() {
		t.Fatal("missing scalar has a value")
	}
	for _, items := range []any{d.Attempts, d.Validation.Errors, d.Validation.Warnings} {
		v := reflect.ValueOf(items)
		if v.IsNil() || v.Len() != 0 {
			t.Fatal("old document has missing list")
		}
	}
}

func TestSignatureComparison(t *testing.T) {
	// Timing measurements cannot establish constant-time comparison. Check the call used by the verifier.
	f := checked(parser.ParseFile(token.NewFileSet(), filepath.Join(sourceRoot(t), "webhooks.go"), nil, 0))
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "VerifyWebhookSignature" {
			continue
		}
		found := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if ok && sel.Sel.Name == "Equal" {
				id, ok := sel.X.(*ast.Ident)
				found = ok && id.Name == "hmac"
			}
			return true
		})
		if !found {
			t.Fatal("signature verification must use hmac.Equal")
		}
		return
	}
	t.Fatal("missing verifier")
}

func TestTimeoutConfiguration(t *testing.T) {
	for name, opts := range map[string]*sdk.ClientOptions{"default": nil, "custom": {
		ConnectTimeout: new(150 * time.Millisecond), RequestTimeout: new(200 * time.Millisecond)},
	} {
		t.Run(name, func(t *testing.T) {
			if opts == nil {
				opts = &sdk.ClientOptions{}
			}
			dialer, timeout := clientconfig.Timeouts(opts.ConnectTimeout, opts.RequestTimeout)
			connect, request := 10*time.Second, 100*time.Second
			if name == "custom" {
				connect = 150 * time.Millisecond
				request = 200 * time.Millisecond
			}
			if dialer.Timeout != connect || timeout != request {
				t.Fatalf("timeouts %v, %v", dialer.Timeout, timeout)
			}
		})
	}
}
