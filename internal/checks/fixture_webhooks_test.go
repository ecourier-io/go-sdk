package ecourier_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	sdk "github.com/ecourier-io/go-sdk"
)

func webhookCase(f object, files string) string {
	w := obj(f["webhook"])
	keys(w, "webhook", "body secret signature")
	keys(obj(w["body"]), "webhook.body", "file")
	keys(obj(f["expect"]), "expect", "parse verify")
	body := checked(os.ReadFile(filepath.Join(files, str(obj(w["body"])["file"]))))
	secret := str(w["secret"])
	expected := obj(f["expect"])
	verified := sdk.VerifyWebhookSignature(body, str(w["signature"]), secret)
	compare(expected["verify"], verified, "expect.verify")
	if p := obj(expected["parse"]); p != nil {
		parseCase(body, p, secret)
	}
	return ""
}

func parseCase(body []byte, want object, secret string) {
	keys(want, "expect.parse", "error class event fields")
	event, err := sdk.ParseWebhookEvent(body)
	if err != nil {
		checkSecret(err, secret)
		checkSecret(err, fixtureKey)
	}
	if name, ok := want["error"]; ok {
		require(name == "invalid_argument" && errors.Is(err, sdk.ErrInvalidArgument), "expect.parse.error")
		return
	}
	require(err == nil, "expect.parse")
	fields := structFields(reflect.ValueOf(event).Elem())
	class := reflect.TypeOf(event).Elem().Name()
	compare(want["class"], class, "expect.parse.class")
	var kind sdk.WebhookEventType
	switch v := event.(type) {
	case *sdk.DocumentWebhook:
		kind = v.Event
		fields["Payload"] = object{"document": publicValue(reflect.ValueOf(v.Document))}
	case *sdk.UnknownWebhook:
		kind = v.Event
		fields["Event"] = v.EventName
		fields["Payload"] = nil
		if v.Payload != nil {
			fields["Payload"] = jsonValue(v.Payload)
		}
	default:
		panic(mismatch("expect.parse.class"))
	}
	compare(want["event"], strings.ReplaceAll(string(kind), ".", ""), "expect.parse.event")
	compare(want["fields"], fields, "expect.parse.fields")
}
