package ecourier

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// Check the wire grammar before time.Parse, which also accepts commas and normalizes some offsets.
var timestampForm = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T` +
	`([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

type reader struct {
	response *http.Response
	webhook  bool
}

func readModel[T any](reply *exchangeResponse, err error) (T, error) {
	var result T
	if err != nil {
		return result, err
	}
	err = decodeModel(reply.body, reflect.ValueOf(&result).Elem(), reader{response: reply.response})
	return result, err
}

func decodeModel(data []byte, dest reflect.Value, r reader) error {
	var obj map[string]json.RawMessage
	err := json.Unmarshal(data, &obj)
	if err != nil || obj == nil {
		return &UnexpectedResponseError{Message: "expected a JSON object", Response: r.response,
			Err: safeParseCause(err)}
	}
	return r.object(obj, dest)
}

func safeSyntax(err error) error {
	var original *json.SyntaxError
	if !errors.As(err, &original) {
		return nil
	}
	// Obtain a parser diagnostic independent of the bytes that failed, preserving its offset.
	var safe *json.SyntaxError
	if errors.As(json.Unmarshal(nil, new(string)), &safe) {
		safe.Offset = original.Offset
	}
	return safe
}

func (r reader) object(obj map[string]json.RawMessage, dest reflect.Value) error {
	typ := dest.Type()
	for i := 0; i < dest.NumField(); i++ {
		field := typ.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if err := r.property(obj[name], dest.Field(i), typ.Name(), name); err != nil {
			return err
		}
	}
	return nil
}

func (r reader) property(raw json.RawMessage, dest reflect.Value, class, field string) error {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		if dest.Kind() == reflect.Pointer {
			return nil
		}
		if r.webhook && len(raw) == 0 {
			switch dest.Kind() {
			case reflect.Slice:
				dest.Set(reflect.MakeSlice(dest.Type(), 0, 0))
			case reflect.Struct:
				if dest.Type() != reflect.TypeFor[time.Time]() {
					return r.object(nil, dest)
				}
			}
			return nil
		}
		return &MissingResponseFieldError{Message: "missing " + class + "." + field,
			DataClass: class, Field: field, Response: r.response}
	}
	if dest.Kind() == reflect.Pointer {
		dest.Set(reflect.New(dest.Type().Elem()))
		dest = dest.Elem()
	}
	return r.value(raw, dest, class, field)
}

func (r reader) value(raw json.RawMessage, dest reflect.Value, class, field string) error {
	bad := &InvalidResponseFieldError{Message: "invalid " + class + "." + field,
		DataClass: class, Field: field, Response: r.response}
	if bytes.Equal(raw, []byte("null")) {
		return bad
	}
	switch {
	case dest.Type() == reflect.TypeFor[time.Time]():
		return readTimestamp(raw, dest, bad)
	case dest.Kind() == reflect.Struct:
		var object map[string]json.RawMessage
		if err := json.Unmarshal(raw, &object); err != nil {
			return bad.withCause(err)
		}
		return r.object(object, dest)
	case dest.Kind() == reflect.Slice:
		return r.list(raw, dest, bad)
	}
	if err := json.Unmarshal(raw, dest.Addr().Interface()); err != nil {
		return bad.withCause(err)
	}
	return nil
}

func readTimestamp(raw json.RawMessage, dest reflect.Value, bad *InvalidResponseFieldError) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return bad.withCause(err)
	}
	if !timestampForm.MatchString(s) || strings.HasPrefix(s, "0000") {
		return bad
	}
	instant, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return bad.withCause(err)
	}
	dest.Set(reflect.ValueOf(instant))
	return nil
}

func (r reader) list(raw json.RawMessage, dest reflect.Value, bad *InvalidResponseFieldError) error {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return bad.withCause(err)
	}
	dest.Set(reflect.MakeSlice(dest.Type(), len(items), len(items)))
	for i, item := range items {
		if err := r.value(item, dest.Index(i), bad.DataClass, bad.Field); err != nil {
			return err
		}
	}
	return nil
}

func (e *InvalidResponseFieldError) withCause(err error) error {
	e.Err = safeParseCause(err)
	return e
}

func safeParseCause(err error) error {
	// Preserve the parser diagnostic type without any input text in its fields.
	if t, ok := errors.AsType[*time.ParseError](err); ok {
		return &time.ParseError{Layout: t.Layout, Message: ": invalid timestamp"}
	}
	if t, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return &json.UnmarshalTypeError{Value: "incompatible JSON value", Type: t.Type, Offset: t.Offset}
	}
	return safeSyntax(err)
}
