package ecourier_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/ecourier-io/go-sdk"
)

// These payloads use independent wire names and distinct values for adjacent properties.
const invoiceFields = `{
"type":"Invoice","id":"inv","uuid":"unique","issue_date":"2025-01-03","due_date":"2025-02-03",
"invoice_document_references":[{"id":"previous","issue_date":"2025-01-02"}],"order_reference":"order","currency":"DKK",
"supplier":PARTY,"customer":PARTY,"lines":[{"id":"line","name":"Travel","description":"Ticket","quantity":"1.050",
"unit_code":"EA","unit_price":"21.00","line_total":"22.05","tax_category":{"code":"S","percent":"25",
"exemption_reason":"reason","tax_amount":"5.51"},"item_id":"12345678","sellers_item_id":"sell","buyers_item_id":"buy"}],
"payment":{"payment_means":[{"id":2,"code":"30","account":{"id":"account","scheme":"IBAN","bank_id":"bank",
"bank_name":"institution"},"remittance_text":"reference"}],"payment_terms_note":"terms"},
"totals":{"subtotal_amount":"22.05","tax_amount":"5.51","total_amount":"27.56"}}`
const partyFields = `{"participant":{"scheme":"GLN","id":"party"},"name":"Business","simplified_address":{
"street_name":"Main Street","city":"Town","postal_code":"1100","country":"DK"},"registration_number":"reg",
"vat_id":"vat","contact":{"name":"Books","email":"a@example.test","phone":"number"}}`

func TestAllRequestFields(t *testing.T) {
	signer := object{"first_name": "given", "last_name": "family", "title": "author"}
	invoice := jsonValue([]byte(strings.ReplaceAll(invoiceFields, "PARTY", partyFields)))
	for _, tc := range []struct {
		op, arg string
		fields  object
	}{
		{"company create", "company", object{"name": "Firm", "country": "DK",
			"company_no": "reg", "signer": signer, "redirect_url": "https://example.test/"}},
		{"company update", "data", object{"name": "New name"}},
		{"participant create", "participant", object{"company_id": "company", "scheme": "GLN", "identifier": "party",
			"channels": []any{"Peppol"}, "capability_set_id": "set"}},
		{"participant update", "data", object{"channels": []any{"NemHandel"}, "capability_set_id": "new-set"}},
		{"invoice", "document", obj(invoice)},
	} {
		t.Run(tc.op, func(t *testing.T) {
			want := tc.fields
			if tc.op == "invoice" {
				want = object{"channel": "Peppol", "document": tc.fields}
			}
			client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
				data := checked(io.ReadAll(r.Body))
				if !reflect.DeepEqual(jsonValue(data), want) {
					t.Errorf("unexpected body %s", data)
				}
				w.WriteHeader(422)
			}, 0)
			v := invocation{ctx: t.Context(), client: client, args: object{tc.arg: tc.fields}}
			err := sendAllFields(v, tc.op)
			checkedError[*sdk.ValidationError](t, err)
		})
	}
}

func sendAllFields(v invocation, op string) error {
	switch op {
	case "company create":
		_, err := v.client.Companies.Create(v.ctx, input[sdk.CreateCompanyData](v, "company"))
		return err
	case "company update":
		_, err := v.client.Companies.Update(v.ctx, "c", input[sdk.UpdateCompanyData](v, "data"))
		return err
	case "participant create":
		_, err := v.client.Participants.Create(v.ctx, input[sdk.CreateParticipantData](v, "participant"))
		return err
	case "participant update":
		_, err := v.client.Participants.Update(v.ctx, "p", input[sdk.UpdateParticipantData](v, "data"))
		return err
	default:
		_, err := v.client.Documents.SendJSON(v.ctx, "Peppol", input[sdk.InvoiceDocumentData](v, "document"), nil)
		return err
	}
}

func TestNullableFields(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field sdk.NullOr[string]
		want  string
	}{
		{"omitted", sdk.NullOr[string]{}, `{}`},
		{"null", sdk.Null[string](), `{"capability_set_id":null}`},
		{"empty", sdk.Value(""), `{"capability_set_id":""}`},
		{"value", sdk.Value("custom"), `{"capability_set_id":"custom"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := string(checked(io.ReadAll(r.Body))); got != tc.want {
					t.Errorf("got %s, want %s", got, tc.want)
				}
				w.WriteHeader(http.StatusUnprocessableEntity)
			}, 0)
			data := sdk.UpdateParticipantData{CapabilitySetID: tc.field}
			_, err := client.Participants.Update(t.Context(), "participant", data)
			checkedError[*sdk.ValidationError](t, err)
		})
	}
}

func TestAllUploadFields(t *testing.T) {
	data := sdk.SubmitAuthorisationPDFData{PDF: []byte{0, 255, 1}, Signer: sdk.CompanyAuthorisationSignerData{
		FirstName: "given", LastName: "family", Title: "director"}}
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		defer r.MultipartForm.RemoveAll()
		want := map[string][]string{"signer[first_name]": {"given"}, "signer[last_name]": {"family"},
			"signer[title]": {"director"}}
		if !reflect.DeepEqual(want, r.MultipartForm.Value) {
			t.Error(r.MultipartForm.Value)
		}
		file, _, err := r.FormFile("pdf")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		if !reflect.DeepEqual(checked(io.ReadAll(file)), data.PDF) {
			t.Error("wrong PDF bytes")
		}
		w.WriteHeader(422)
	}, 0)
	_, err := c.Companies.SubmitAuthorisationPDF(t.Context(), "company", data)
	checkedError[*sdk.ValidationError](t, err)
}

func TestNonJSONRequestValues(t *testing.T) {
	for name, body := range map[string]string{"not JSON": "unquoted", "non-finite": "NaN"} {
		t.Run(name, func(t *testing.T) {
			c := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
				t.Error("unexpected request")
				w.WriteHeader(204)
			}, 0)
			_, err := c.Request(t.Context(), "POST", "/", &sdk.RequestOptions{JSON: json.RawMessage(body)})
			if !errors.Is(err, sdk.ErrInvalidArgument) || strings.Contains(err.Error(), body) {
				t.Fatal(err)
			}
		})
	}
}
