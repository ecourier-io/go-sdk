package ecourier_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	sdk "github.com/ecourier-io/go-sdk"
)

type outcomeValue struct {
	kind  string
	value any
	err   error
}

func result[T any](v T, err error) outcomeValue { return outcomeValue{"result", v, err} }
func raw[T any](v T, err error) outcomeValue    { return outcomeValue{"response", v, err} }

type invocation struct {
	ctx    context.Context
	client *sdk.Client
	args   object
	call   object
	files  string
}

func call(t *testing.T, client *sdk.Client, f object, files string) (string, any, error) {
	c := obj(f["call"])
	inv := invocation{t.Context(), client, obj(c["args"]), c, files}
	if req := obj(f["request"]); req != nil {
		out := inv.request(req)
		return out.kind, out.value, out.err
	}
	if f["operation"] == "lookupParticipant" {
		out := inv.lookup()
		return out.kind, out.value, out.err
	}
	parts := strings.SplitN(str(f["operation"]), ".", 2)
	require(len(parts) == 2, "operation")
	var out outcomeValue
	switch parts[0] {
	case "companies":
		out = inv.company(parts[1])
	case "participants":
		out = inv.participant(parts[1])
	case "documents":
		out = inv.document(parts[1])
	default:
		panic(mismatch("operation"))
	}
	return out.kind, out.value, out.err
}

func (v invocation) company(op string) outcomeValue {
	r := v.client.Companies
	id := str(v.args["company"])
	switch op {
	case "index":
		var o sdk.CompaniesListOptions
		v.options(&o)
		return paging(v.ctx, v.call, r.List(v.ctx, &o))
	case "details":
		keys(v.args, "call.args", "company")
		if v.call["raw"] == true {
			return raw(r.Get(v.ctx, id))
		}
		return result(r.Find(v.ctx, id))
	case "create":
		keys(v.args, "call.args", "company")
		return result(r.Create(v.ctx, input[sdk.CreateCompanyData](v, "company")))
	case "update":
		keys(v.args, "call.args", "company data")
		return result(r.Update(v.ctx, id, input[sdk.UpdateCompanyData](v, "data")))
	case "authorisation.pdf":
		keys(v.args, "call.args", "company data")
		return result(r.SubmitAuthorisationPDF(v.ctx, id, input[sdk.SubmitAuthorisationPDFData](v, "data")))
	case "delete":
		keys(v.args, "call.args", "company")
		return outcomeValue{err: r.Delete(v.ctx, id)}
	default:
		panic(mismatch("operation"))
	}
}

func paging[T any](ctx context.Context, c object, p *sdk.Paginator[T]) outcomeValue {
	if page, ok := c["page"]; ok {
		value, err := p.Page(ctx, num(page))
		return outcomeValue{"page", value, err}
	}
	items := []T{}
	take, limit := c["take"]
	if !limit || num(take) > 0 {
		for item, err := range p.Items() {
			if err != nil {
				return outcomeValue{err: err}
			}
			items = append(items, item)
			if limit && len(items) == num(take) {
				break
			}
		}
	}
	return outcomeValue{"items", items, nil}
}

func input[T any](v invocation, name string) T {
	var value T
	v.assign(reflect.ValueOf(&value).Elem(), v.args[name], "call.args."+name)
	return value
}

func (v invocation) sendOptions(target any) {
	fields := object{}
	for _, key := range []string{"idempotencyKey", "idempotencyKeyTtl"} {
		if value, ok := v.args[key]; ok {
			fields[key] = value
		}
	}
	v.assignFields(reflect.ValueOf(target).Elem(), fields, "call.args")
}

func (v invocation) options(target any) {
	v.assign(reflect.ValueOf(target).Elem(), v.args, "call.args")
}

func assignNullable[T any](v invocation, dest *sdk.NullOr[T], value any, path string) {
	if value == nil {
		*dest = sdk.Null[T]()
		return
	}
	var item T
	v.assign(reflect.ValueOf(&item).Elem(), value, path)
	*dest = sdk.Value(item)
}

func (v invocation) assignStruct(dest reflect.Value, value any, path string) {
	// Use the public constructors for each nullable request type.
	switch target := dest.Addr().Interface().(type) {
	case *time.Time:
		*target = checked(time.Parse(time.RFC3339Nano, str(value)))
	case *sdk.NullOr[string]:
		assignNullable(v, target, value, path)
	case *sdk.NullOr[int]:
		assignNullable(v, target, value, path)
	case *sdk.NullOr[sdk.CompanyAuthorisationSignerData]:
		assignNullable(v, target, value, path)
	case *sdk.NullOr[sdk.InvoiceContactData]:
		assignNullable(v, target, value, path)
	case *sdk.NullOr[sdk.InvoiceTaxCategoryData]:
		assignNullable(v, target, value, path)
	case *sdk.NullOr[[]sdk.InvoiceDocumentReferenceData]:
		assignNullable(v, target, value, path)
	case *sdk.NullOr[[]sdk.InvoicePaymentMeansData]:
		assignNullable(v, target, value, path)
	default:
		require(!strings.HasPrefix(dest.Type().Name(), "NullOr["), path)
		v.assignFields(dest, obj(value), path)
	}
}

func (v invocation) assign(dest reflect.Value, value any, path string) {
	switch dest.Kind() {
	case reflect.Struct:
		v.assignStruct(dest, value, path)
	case reflect.Slice:
		v.assignList(dest, value, path)
	case reflect.Pointer:
		dest.Set(reflect.New(dest.Type().Elem()))
		v.assign(dest.Elem(), value, path)
	case reflect.String:
		dest.SetString(str(value))
	case reflect.Bool:
		dest.SetBool(value == true)
	case reflect.Int:
		dest.SetInt(int64(num(value)))
	default:
		panic(fmt.Errorf("unsupported argument %s", path))
	}
}

func (v invocation) assignFields(dest reflect.Value, values object, path string) {
	for name, value := range values {
		field := dest.FieldByName(fieldName(name))
		require(field.IsValid(), path+"."+name)
		v.assign(field, value, path+"."+name)
	}
}

func (v invocation) assignList(dest reflect.Value, value any, path string) {
	if dest.Type() == reflect.TypeFor[[]byte]() {
		dest.SetBytes(checked(os.ReadFile(filepath.Join(v.files, str(obj(value)["file"])))))
		return
	}
	items, ok := value.([]any)
	if !ok {
		items = []any{value}
	}
	dest.Set(reflect.MakeSlice(dest.Type(), len(items), len(items)))
	for i, item := range items {
		v.assign(dest.Index(i), item, indexed(path, i))
	}
}

func stream[T any](v T, err error) outcomeValue { return outcomeValue{"stream", v, err} }
func (v invocation) document(op string) outcomeValue {
	r := v.client.Documents
	id := str(v.args["document"])
	switch op {
	case "index":
		var o sdk.DocumentsListOptions
		v.options(&o)
		return paging(v.ctx, v.call, r.List(v.ctx, &o))
	case "details":
		keys(v.args, "call.args", "document")
		if v.call["raw"] == true {
			return raw(r.Get(v.ctx, id))
		}
		return result(r.Find(v.ctx, id))
	case "send-json":
		keys(v.args, "call.args", "document channel idempotencyKey idempotencyKeyTtl")
		var options sdk.DocumentsSendJSONOptions
		v.sendOptions(&options)
		return result(r.SendJSON(v.ctx, sdk.Channel(str(v.args["channel"])),
			input[sdk.InvoiceDocumentData](v, "document"), &options))
	case "send-xml":
		return v.sendXML()
	default:
		return v.documentContent(op, id)
	}
}

func (v invocation) sendXML() outcomeValue {
	args := v.args
	keys(args, "call.args", "xml channel senderScheme senderId recipientScheme recipientId "+
		"idempotencyKey idempotencyKeyTtl")
	var options sdk.DocumentsSendXMLOptions
	v.sendOptions(&options)
	return result(v.client.Documents.SendXML(v.ctx, input[[]byte](v, "xml"), sdk.Channel(str(args["channel"])),
		sdk.IdentifierScheme(str(args["senderScheme"])), str(args["senderId"]),
		sdk.IdentifierScheme(str(args["recipientScheme"])), str(args["recipientId"]), &options))
}

func (v invocation) documentContent(op, id string) outcomeValue {
	r := v.client.Documents
	switch op {
	case "get-xml":
		keys(v.args, "call.args", "document")
		return stream(r.ContentAsXML(v.ctx, id))
	case "get-html":
		keys(v.args, "call.args", "document locale")
		return stream(r.RenderAsHTML(v.ctx, id, &sdk.DocumentsRenderAsHTMLOptions{Locale: v.locale()}))
	case "get-pdf":
		keys(v.args, "call.args", "document locale")
		return stream(r.RenderAsPDF(v.ctx, id, &sdk.DocumentsRenderAsPDFOptions{Locale: v.locale()}))
	case "mark-delivered":
		keys(v.args, "call.args", "document delivered")
		value, ok := v.args["delivered"].(bool)
		options := &sdk.DocumentsMarkDeliveredOptions{}
		if ok {
			options.Delivered = &value
		}
		return result(r.MarkDelivered(v.ctx, id, options))
	default:
		panic(mismatch("operation"))
	}
}

func (v invocation) locale() *sdk.Locale {
	if s, ok := v.args["locale"].(string); ok {
		locale := sdk.Locale(s)
		return &locale
	}
	return nil
}

func (v invocation) participant(op string) outcomeValue {
	r := v.client.Participants
	id := str(v.args["participant"])
	switch op {
	case "index":
		var o sdk.ParticipantsListOptions
		v.options(&o)
		return paging(v.ctx, v.call, r.List(v.ctx, &o))
	case "details":
		keys(v.args, "call.args", "participant")
		if v.call["raw"] == true {
			return raw(r.Get(v.ctx, id))
		}
		return result(r.Find(v.ctx, id))
	case "create":
		keys(v.args, "call.args", "participant")
		return result(r.Create(v.ctx, input[sdk.CreateParticipantData](v, "participant")))
	case "update":
		keys(v.args, "call.args", "participant data")
		return result(r.Update(v.ctx, id, input[sdk.UpdateParticipantData](v, "data")))
	case "delete":
		keys(v.args, "call.args", "participant")
		return outcomeValue{err: r.Delete(v.ctx, id)}
	default:
		panic(mismatch("operation"))
	}
}

func (v invocation) lookup() outcomeValue {
	keys(v.args, "call.args", "channel scheme participantId")
	ch := sdk.Channel(str(v.args["channel"]))
	scheme := sdk.IdentifierScheme(str(v.args["scheme"]))
	id := str(v.args["participantId"])
	if v.call["raw"] == true {
		return raw(v.client.Lookup.Get(v.ctx, ch, scheme, id))
	}
	return result(v.client.Lookup.FindParticipant(v.ctx, ch, scheme, id))
}

func (v invocation) request(req object) outcomeValue {
	keys(req, "request", "method path query headers json body")
	o := sdk.RequestOptions{Query: query(obj(req["query"])), Headers: map[string]string{}}
	for k, x := range obj(req["headers"]) {
		o.Headers[k] = str(x)
	}
	if value, ok := req["json"]; ok {
		o.JSON = checked(json.Marshal(value))
	}
	if file := obj(req["body"]); file != nil {
		o.Body = checked(os.ReadFile(filepath.Join(v.files, str(file["file"]))))
	}
	return raw(v.client.Request(v.ctx, str(req["method"]), str(req["path"]), &o))
}
