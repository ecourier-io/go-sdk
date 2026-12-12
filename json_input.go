package ecourier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

func checkJSON(data []byte, apiKey string) error {
	if !json.Valid(data) {
		return invalid("JSON")
	}
	// Only invalid bytes and Unicode escapes can require a closer look at individual strings.
	if utf8.Valid(data) && !bytes.Contains(data, []byte(`\u`)) {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	validator := jsonValidator{decoder: decoder, data: data, apiKey: apiKey}
	return validator.value(nil)
}

type jsonValidator struct {
	decoder *json.Decoder
	data    []byte
	apiKey  string
}

type jsonStep struct {
	name  string
	index int // -1 for an object member, including the empty name.
}

// Walk the original bytes with one decoder. Only build a printable path on failure.
func (v jsonValidator) value(path []jsonStep) error {
	start := v.decoder.InputOffset()
	token, err := v.decoder.Token()
	if err != nil {
		return invalid("JSON")
	}
	switch value := token.(type) {
	case json.Delim:
		return v.container(value, path)
	case string:
		if !v.validString(start) {
			return invalid(v.fieldPath(path))
		}
	}
	return nil
}

func (v jsonValidator) container(open json.Delim, path []jsonStep) error {
	for i := 0; v.decoder.More(); i++ {
		step := jsonStep{index: i}
		if open == '{' {
			start := v.decoder.InputOffset()
			key, err := v.decoder.Token()
			name, ok := key.(string)
			if err != nil || !ok || !v.validString(start) {
				return invalid(v.fieldPath(path) + " key")
			}
			step = jsonStep{name: name, index: -1}
		}
		if err := v.value(append(path, step)); err != nil {
			return err
		}
	}
	if _, err := v.decoder.Token(); err != nil {
		return invalid("JSON")
	}
	return nil
}

func (v jsonValidator) fieldPath(path []jsonStep) string {
	var field strings.Builder
	field.WriteString("JSON")
	for _, step := range path {
		if step.index < 0 {
			field.WriteByte('.')
			field.WriteString(step.name)
		} else {
			fmt.Fprintf(&field, "[%d]", step.index)
		}
	}
	return strings.ReplaceAll(field.String(), v.apiKey, "[redacted]")
}

// Token replaces malformed Unicode. Check its original spelling, excluding separators.
func (v jsonValidator) validString(start int64) bool {
	raw := bytes.TrimLeft(v.data[start:v.decoder.InputOffset()], " \n\t\r,:")
	if !utf8.Valid(raw) {
		return false
	}
	for i := 1; i < len(raw)-1; i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		code, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		if err != nil {
			return false
		}
		i += 4
		if code < 0xd800 || code > 0xdfff {
			continue
		}
		if code >= 0xdc00 || !lowSurrogate(raw[i+1:]) {
			return false
		}
		i += 6
	}
	return true
}

func lowSurrogate(raw []byte) bool {
	if len(raw) < 6 || !strings.HasPrefix(string(raw[:2]), "\\u") {
		return false
	}
	n, err := strconv.ParseUint(string(raw[2:6]), 16, 16)
	return err == nil && n >= 0xdc00 && n <= 0xdfff
}
