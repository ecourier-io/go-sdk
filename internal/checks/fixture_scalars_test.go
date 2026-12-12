package ecourier_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFixtureNumbersKeepTheirPrecision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "numbers.yaml")
	data := []byte("values: [9007199254740992, 9007199254740993, .123456789012345678901, '9007199254740993', 1e500]")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	values := arr(fixture(path)["values"])
	encoded := string(checked(json.Marshal(values)))
	const expected = `[9007199254740992,9007199254740993,0.123456789012345678901,"9007199254740993",1e500]`
	if encoded != expected || sameJSON(values[0], values[1]) {
		t.Fatalf("numeric values changed: %s", encoded)
	}
	if !sameJSON(jsonValue([]byte(`{"n":[1000.00000]}`)), jsonValue([]byte(`{"n":[1e3]}`))) {
		t.Fatal("equivalent JSON numbers compared differently")
	}
}

func TestFixtureTimestampComparison(t *testing.T) {
	const instant = "2026-02-01T10:00:00.123Z"
	for _, other := range []string{"2026-02-01T10:00:00,123Z", "2026-02-01T10:00:00.1230000000Z",
		"2026-02-01T11:00:00.123+00:60"} {
		if sameText(instant, other) || sameText(other, instant) || !sameText(other, other) {
			t.Fatalf("invalid timestamp must compare as literal text: %q", other)
		}
	}
	if !sameText(instant, "2026-02-01T11:00:00.123456789+01:00") {
		t.Fatal("same instant to the millisecond compared differently")
	}
}

func TestFixtureRequestRequiresSingletonHeaders(t *testing.T) {
	for name, header := range map[string]http.Header{
		"duplicate authorization": {"Authorization": {"Bearer " + fixtureKey, "second"}, "X-Expected": {""}},
		"duplicate header":        {"Authorization": {"Bearer " + fixtureKey}, "X-Expected": {"", "second"}},
		"missing header":          {"Authorization": {"Bearer " + fixtureKey}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if failure := recover(); failure != mismatch("request.headers") {
					t.Fatalf("expected a header mismatch, got %v", failure)
				}
			}()
			req := httptest.NewRequest("GET", "/v1", nil)
			req.Header = header
			state := exchanges{}
			state.checkRequest(req, object{"method": "GET", "path": "", "headers": object{"X-Expected": ""}}, "request")
		})
	}
}
