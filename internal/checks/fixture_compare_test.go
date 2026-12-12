package ecourier_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	sdk "github.com/ecourier-io/go-sdk"
)

func fieldName(wire string) string {
	parts := strings.Split(wire, "_")
	for i, part := range parts {
		switch strings.ToLower(part) {
		case "api", "html", "id", "json", "pdf", "url", "uuid", "xml":
			parts[i] = strings.ToUpper(part)
		default:
			if part != "" {
				parts[i] = strings.ToUpper(part[:1]) + part[1:]
			}
		}
	}
	name := strings.Join(parts, "")
	for _, suffix := range []string{"Id", "Url", "Json", "Xml", "Html", "Pdf", "Uuid"} {
		if prefix, ok := strings.CutSuffix(name, suffix); ok {
			return prefix + strings.ToUpper(suffix)
		}
	}
	return name
}

func publicValue(value reflect.Value) any {
	if !value.IsValid() {
		return nil
	}
	switch value.Kind() {
	case reflect.Pointer, reflect.Interface:
		if value.IsNil() {
			return nil
		}
		return publicValue(value.Elem())
	case reflect.Struct:
		if stamp, ok := value.Interface().(time.Time); ok {
			return stamp.Format(time.RFC3339Nano)
		}
		return structFields(value)
	case reflect.Slice:
		items := make([]any, value.Len())
		for i := range items {
			items[i] = publicValue(value.Index(i))
		}
		return items
	default:
		return jsonValue(checked(json.Marshal(value.Interface())))
	}
}

// modelFields indexes exported Go fields independently of the SDK's wire tags.
type modelFields map[string]any

func structFields(value reflect.Value) modelFields {
	out := modelFields{}
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		out[field.Name] = publicValue(value.Field(i))
	}
	return out
}

func compare(want, got any, path string) {
	switch v := want.(type) {
	case object:
		actual := obj(got)
		fields, typed := got.(modelFields)
		require(actual != nil || typed, path)
		for _, k := range slices.Sorted(maps.Keys(v)) {
			item := actual[k]
			if typed {
				item = fields[fieldName(k)]
			}
			compare(v[k], item, path+"."+k)
		}
	case []any:
		items, ok := got.([]any)
		require(ok && len(items) == len(v), path)
		for i, x := range v {
			compare(x, items[i], indexed(path, i))
		}
	case string:
		require(sameText(v, got), path)
	default:
		require(sameJSON(want, got), path)
	}
}

// Request bodies require exact keys and literal strings. Compare JSON numbers by their exact decimal value.
func sameJSON(left, right any) bool {
	switch value := left.(type) {
	case object:
		other, ok := right.(object)
		return ok && maps.EqualFunc(value, other, sameJSON)
	case []any:
		other, ok := right.([]any)
		return ok && slices.EqualFunc(value, other, sameJSON)
	case json.Number:
		other, ok := right.(json.Number)
		if !ok || value == other {
			return ok
		}
		a, validA := new(big.Rat).SetString(value.String())
		b, validB := new(big.Rat).SetString(other.String())
		return validA && validB && a.Cmp(b) == 0
	default:
		return reflect.DeepEqual(left, right)
	}
}

var fixtureTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T` +
	`([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func isFixtureTimestamp(value string) bool {
	return fixtureTimestamp.MatchString(value) && !strings.HasPrefix(value, "0000")
}

func sameText(want string, got any) bool {
	actual, ok := got.(string)
	if !ok {
		return false
	}
	if want == actual {
		return true
	}
	if !isFixtureTimestamp(want) || !isFixtureTimestamp(actual) {
		return false
	}
	a, err := time.Parse(time.RFC3339Nano, want)
	b, other := time.Parse(time.RFC3339Nano, actual)
	return err == nil && other == nil && a.UnixMilli() == b.UnixMilli()
}

func responseValue(r *http.Response, path string) object {
	defer r.Body.Close()
	data := checked(io.ReadAll(r.Body))
	value := object{"status": json.Number(strconv.Itoa(r.StatusCode))}
	require(json.Valid(data), path+".json")
	value["json"] = jsonValue(data)
	return value
}

func outcome(kind string, value any, err error, want object, files string) {
	if err != nil {
		checkSecret(err, fixtureKey)
		if want["error"] == nil {
			unexpected(want)
		}
		errorFields := errorValue(err, obj(want["error"]))
		compare(want["error"], errorFields, "expect.error")
		return
	}
	if want["error"] != nil {
		require(false, "expect.error")
	}
	if kind == "" {
		require(len(want) == 0, "expect")
		return
	}
	expected, ok := want[kind]
	if !ok {
		unexpected(want)
	}
	switch kind {
	case "response":
		value = responseValue(value.(*http.Response), "expect.response")
	case "stream":
		stream := value.(io.ReadCloser)
		defer stream.Close()
		data := checked(io.ReadAll(stream))
		file := checked(os.ReadFile(filepath.Join(files, str(obj(expected)["file"]))))
		require(slices.Equal(data, file), "expect.stream")
		return
	default:
		value = publicValue(reflect.ValueOf(value))
	}
	compare(expected, value, "expect."+kind)
}

func unexpected(want object) {
	for key := range want {
		require(false, "expect."+key)
	}
	require(false, "expect")
}

func checkSecret(err error, secret string) {
	forms := []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%+v", err)}
	value := reflect.Indirect(reflect.ValueOf(err))
	if value.Kind() == reflect.Struct {
		field := value.FieldByName("Message")
		if field.IsValid() && field.Kind() == reflect.String {
			forms = append(forms, field.String())
		}
	}
	for _, form := range forms {
		require(secret == "" || !strings.Contains(form, secret), "error string disclosed credential")
	}
}

func errorValue(err error, want object) object {
	out := object{"type": errorKind(err)}
	require(out["type"] == want["type"], "expect.error.type")
	var response *http.Response
	var api *sdk.Error
	var decoding *sdk.UnexpectedResponseError
	if errors.As(err, &api) {
		response = api.Response
		out["status"] = json.Number(strconv.Itoa(api.Status))
		out["code"] = publicValue(reflect.ValueOf(api.ErrorCode))
		out["message"] = api.Message
	}
	if errors.As(err, &decoding) {
		response = decoding.Response
	}
	if want["response"] != nil && response != nil {
		out["response"] = responseValue(response, "expect.error.response")
	}
	errorDetails(out, err)
	for k := range want {
		_, ok := out[k]
		require(ok, "expect.error."+k)
	}
	return out
}

func errorDetails(out object, err error) {
	switch e := err.(type) {
	case *sdk.MissingResponseFieldError:
		out["dataClass"] = e.DataClass
		out["field"] = e.Field
	case *sdk.InvalidResponseFieldError:
		out["dataClass"] = e.DataClass
		out["field"] = e.Field
	case *sdk.ValidationError:
		out["fields"] = jsonValue(checked(json.Marshal(e.Errors)))
	case *sdk.RateLimitExceededError:
		out["retryAfter"] = publicValue(reflect.ValueOf(e.RetryAfter))
		out["limit"] = publicValue(reflect.ValueOf(e.Limit))
		out["remaining"] = publicValue(reflect.ValueOf(e.Remaining))
		out["resetsAt"] = publicValue(reflect.ValueOf(e.ResetsAt))
	}
}

func errorKind(err error) string {
	if errors.Is(err, sdk.ErrInvalidArgument) {
		return "invalid_argument"
	}
	names := map[reflect.Type]string{
		reflect.TypeFor[*sdk.Error]():                     "api",
		reflect.TypeFor[*sdk.BadRequestError]():           "bad_request",
		reflect.TypeFor[*sdk.AuthenticationError]():       "authentication",
		reflect.TypeFor[*sdk.PaymentRequiredError]():      "payment_required",
		reflect.TypeFor[*sdk.ForbiddenError]():            "forbidden",
		reflect.TypeFor[*sdk.NotFoundError]():             "not_found",
		reflect.TypeFor[*sdk.GoneError]():                 "gone",
		reflect.TypeFor[*sdk.ValidationError]():           "validation",
		reflect.TypeFor[*sdk.FailedDependencyError]():     "failed_dependency",
		reflect.TypeFor[*sdk.RateLimitExceededError]():    "rate_limit_exceeded",
		reflect.TypeFor[*sdk.NetworkError]():              "network",
		reflect.TypeFor[*sdk.UnexpectedResponseError]():   "unexpected_response",
		reflect.TypeFor[*sdk.MissingResponseFieldError](): "missing_response_field",
		reflect.TypeFor[*sdk.InvalidResponseFieldError](): "invalid_response_field",
	}
	return names[reflect.TypeOf(err)]
}
