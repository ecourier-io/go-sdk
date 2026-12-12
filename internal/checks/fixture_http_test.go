package ecourier_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	sdk "github.com/ecourier-io/go-sdk"
)

const fixtureKey = "test-api-key"

type exchanges struct {
	mu      sync.Mutex
	list    []any
	count   int
	failure string
	files   string
}

func restCase(t *testing.T, f object, files string) string {
	state := &exchanges{list: arr(f["exchanges"]), files: files}
	server := httptest.NewServer(http.HandlerFunc(state.serve))
	defer server.Close()
	client := checked(sdk.NewClient(fixtureKey, &sdk.ClientOptions{BaseURL: server.URL + "/v1"}))
	kind, value, err := call(t, client, f, files)
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.failure != "" {
		return state.failure
	}
	require(state.count == len(state.list), indexed("exchanges", state.count))
	outcome(kind, value, err, obj(f["expect"]), files)
	return ""
}

func (s *exchanges) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := indexed("exchanges", s.count)
	defer func() {
		if v := recover(); v != nil {
			s.failure = fmt.Sprint(v)
			w.WriteHeader(500)
		}
	}()
	require(s.count < len(s.list), path)
	exchange := obj(s.list[s.count])
	s.count++
	keys(exchange, path, "request response")
	s.checkRequest(r, obj(exchange["request"]), path+".request")
	s.reply(w, obj(exchange["response"]), path+".response")
}

func (s *exchanges) checkRequest(r *http.Request, want object, path string) {
	keys(want, path, "method path query headers json body form")
	require(r.Method == want["method"], path+".method")
	require(reflect.DeepEqual(segments(r.URL.EscapedPath()), segments("/v1"+str(want["path"]))), path+".path")
	require(reflect.DeepEqual(r.URL.Query(), query(obj(want["query"]))), path+".query")
	require(headerMatches(r.Header.Values("Authorization"), "Bearer "+fixtureKey), path+".headers")
	for k, v := range obj(want["headers"]) {
		require(headerMatches(r.Header.Values(k), v), path+".headers")
	}
	s.checkBody(r, want, path)
}

func headerMatches(actual []string, want any) bool {
	if len(actual) != 1 {
		return false
	}
	if pattern := obj(want); pattern != nil {
		if len(pattern) != 1 || pattern["matches"] == nil {
			return false
		}
		return checked(regexp.MatchString("^(?:"+str(pattern["matches"])+")$", actual[0]))
	}
	return actual[0] == want
}

func segments(path string) []string {
	parts := strings.Split(path, "/")
	for i, s := range parts {
		parts[i] = checked(url.PathUnescape(s))
	}
	return parts
}

func query(input object) url.Values {
	out := url.Values{}
	for k, v := range input {
		values, ok := v.([]any)
		if !ok {
			values = []any{v}
		}
		for _, item := range values {
			out.Add(k, fmt.Sprint(item))
		}
	}
	return out
}

func (s *exchanges) file(ref any) []byte {
	return checked(os.ReadFile(filepath.Join(s.files, str(obj(ref)["file"]))))
}

func (s *exchanges) checkBody(r *http.Request, want object, path string) {
	if form := obj(want["form"]); form != nil {
		s.checkForm(r, form, path+".form")
		return
	}
	data := checked(io.ReadAll(r.Body))
	if expected, ok := want["json"]; ok {
		require(json.Valid(data) && sameJSON(jsonValue(data), expected), path+".json")
		return
	}
	if file, ok := want["body"]; ok {
		keys(obj(file), path+".body", "file")
		require(bytes.Equal(data, s.file(file)), path+".body")
		return
	}
	if len(data) > 0 && json.Valid(data) {
		require(false, path+".json")
	}
	require(len(data) == 0, path+".body")
}

func (s *exchanges) checkForm(r *http.Request, want object, path string) {
	reader, err := r.MultipartReader()
	require(err == nil, path)
	seen := map[string]bool{}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		require(err == nil, path)
		name := part.FormName()
		value, ok := want[name]
		require(ok && !seen[name], path)
		seen[name] = true
		data := checked(io.ReadAll(part))
		if ref := obj(value); ref != nil {
			keys(ref, path, "file filename")
			require(part.FileName() != "" && bytes.Equal(data, s.file(ref)), path)
			if ref["filename"] != "*" {
				require(part.FileName() == ref["filename"], path)
			}
		} else {
			require(string(data) == value && part.FileName() == "", path)
		}
	}
	require(len(seen) == len(want), path)
}

func (s *exchanges) reply(w http.ResponseWriter, response object, path string) {
	keys(response, path, "status headers json body disconnect cut_off")
	if response["disconnect"] == true {
		disconnect(w)
		return
	}
	var data []byte
	if value, ok := response["json"]; ok {
		data = checked(json.Marshal(value))
		w.Header().Set("Content-Type", "application/json")
	}
	if file := response["body"]; file != nil {
		data = s.file(file)
	}
	for k, v := range obj(response["headers"]) {
		w.Header().Set(k, str(v))
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(num(response["status"]))
	if response["cut_off"] == true {
		checked(w.Write(data[:len(data)/2]))
		if err := http.NewResponseController(w).Flush(); err != nil {
			panic(err)
		}
		disconnect(w)
		return
	}
	checked(w.Write(data))
}

func disconnect(w http.ResponseWriter) {
	conn, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		panic(err)
	}
	if err = conn.Close(); err != nil {
		panic(err)
	}
}
