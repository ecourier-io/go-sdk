package ecourier

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"
)

// NullOr represents a nullable request field. Its zero value omits the field.
// Use Null to send JSON null or Value to send a value, including a zero value.
type NullOr[T any] struct {
	value T
	state fieldState
}

type fieldState uint8

const (
	omitted fieldState = iota
	explicitNull
	present
)

// Null sets a request field to JSON null.
func Null[T any]() NullOr[T] { return NullOr[T]{state: explicitNull} }

// Value sets a request field to v, even when v is the zero value of T.
func Value[T any](v T) NullOr[T] { return NullOr[T]{value: v, state: present} }

func (field NullOr[T]) requestValue() (any, fieldState) {
	return field.value, field.state
}

func modelJSON(value any, path string) (json.RawMessage, error) {
	encoded, err := wireValue(reflect.ValueOf(value), path)
	if err != nil {
		return nil, err
	}
	return json.Marshal(encoded)
}

func wireValue(value reflect.Value, path string) (any, error) {
	switch value.Kind() {
	case reflect.Struct:
		return wireObject(value, path)
	case reflect.Slice:
		return wireList(value, path)
	case reflect.Pointer:
		return wireValue(value.Elem(), path)
	case reflect.String:
		if !utf8.ValidString(value.String()) {
			return nil, invalid(path)
		}
	}
	return value.Interface(), nil
}

func wireObject(value reflect.Value, path string) (map[string]any, error) {
	result := make(map[string]any, value.NumField())
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		member := value.Field(i)
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if nullable, ok := member.Interface().(interface{ requestValue() (any, fieldState) }); ok {
			v, state := nullable.requestValue()
			switch state {
			case omitted:
				continue
			case explicitNull:
				result[key] = nil
				continue
			}
			member = reflect.ValueOf(v)
		} else if field.Tag.Get("optional") == "yes" && member.IsNil() {
			continue
		}
		encoded, err := wireValue(member, path+"."+field.Name)
		if err != nil {
			return nil, err
		}
		result[key] = encoded
	}
	return result, nil
}

func wireList(value reflect.Value, path string) ([]any, error) {
	if value.IsNil() {
		return nil, nil
	}
	result := make([]any, value.Len())
	for i := range result {
		item, err := wireValue(value.Index(i), fmt.Sprintf("%s[%d]", path, i))
		if err != nil {
			return nil, err
		}
		result[i] = item
	}
	return result, nil
}
