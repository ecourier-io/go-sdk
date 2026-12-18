package ecourier

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DocumentsResource submits documents and reads their delivery state and content.
type DocumentsResource struct{ transport *transport }

// DocumentsListOptions filters document history.
type DocumentsListOptions struct {
	// Status filters by processing state.
	Status []DocumentStatus
	// Channel filters by network.
	Channel []Channel
	// CompanyID filters by company registration.
	CompanyID []string
	// Direction filters incoming or outgoing traffic.
	Direction []Direction
	// PerPage selects the number of items from 1 to 100. The default is 25.
	PerPage *int
	// Type selects business document types.
	Type []DocumentType
	// UblID matches exact business document numbers.
	UblID []string
	// UblUUID matches exact business document UUIDs.
	UblUUID []string
	// CreatedFrom is the inclusive creation time bound.
	CreatedFrom *time.Time
	// CreatedTo is the exclusive creation time bound.
	CreatedTo *time.Time
}

// List returns a paginator for documents matching options. Requests begin on iteration or Page.
func (r DocumentsResource) List(ctx context.Context, options *DocumentsListOptions) *Paginator[DocumentListItemData] {
	if options == nil {
		options = &DocumentsListOptions{}
	}
	q := pageParams(options.PerPage)
	filter(q, "status", options.Status)
	filter(q, "channel", options.Channel)
	filter(q, "company_id", options.CompanyID)
	filter(q, "direction", options.Direction)
	filter(q, "type", options.Type)
	filter(q, "ubl_id", options.UblID)
	filter(q, "ubl_uuid", options.UblUUID)
	if options.CreatedFrom != nil {
		q.Set("filter[created_from]", options.CreatedFrom.UTC().Format(time.RFC3339Nano))
	}
	if options.CreatedTo != nil {
		q.Set("filter[created_to]", options.CreatedTo.UTC().Format(time.RFC3339Nano))
	}
	return list[DocumentListItemData](ctx, r.transport, "/documents", q)
}

// Find returns the current state and delivery attempts for document.
func (r DocumentsResource) Find(ctx context.Context, document string) (DocumentData, error) {
	return readModel[DocumentData](r.retrieve(ctx, document, "", nil, false))
}

// Get returns the HTTP response for Find. The caller closes the response body.
func (r DocumentsResource) Get(ctx context.Context, document string) (*http.Response, error) {
	return rawResponse(r.retrieve(ctx, document, "", nil, true))
}

// DocumentsSendJSONOptions controls replay of a JSON submission.
type DocumentsSendJSONOptions struct {
	// IdempotencyKey identifies repeated attempts at the same submission.
	IdempotencyKey *string
	// IdempotencyKeyTtl is the lifetime of the key in seconds.
	IdempotencyKeyTtl *int
}

// DocumentsSendXMLOptions controls replay of an XML submission.
type DocumentsSendXMLOptions struct {
	// IdempotencyKey identifies repeated attempts at the same submission.
	IdempotencyKey *string
	// IdempotencyKeyTtl is the lifetime of the key in seconds.
	IdempotencyKeyTtl *int
}

func submissionHeaders(headers map[string]string, key *string, ttl *int) error {
	if key != nil {
		if strings.Trim(*key, " \t") != *key || !headerValue(*key) {
			return invalid("idempotencyKey")
		}
		headers["Idempotency-Key"] = *key
	}
	if ttl != nil {
		headers["Idempotency-Key-TTL"] = strconv.Itoa(*ttl)
	}
	return nil
}

// SendJSON submits document to channel as an invoice or credit note and returns its tracking identifier.
func (r DocumentsResource) SendJSON(ctx context.Context, channel Channel,
	document InvoiceDocumentData, options *DocumentsSendJSONOptions) (SendDocumentData, error) {
	headers := make(map[string]string)
	if options != nil {
		if err := submissionHeaders(headers, options.IdempotencyKey, options.IdempotencyKeyTtl); err != nil {
			return SendDocumentData{}, err
		}
	}
	body, err := modelJSON(document, "document")
	if err != nil {
		return SendDocumentData{}, err
	}
	network, err := modelJSON(channel, "channel")
	if err != nil {
		return SendDocumentData{}, err
	}
	payload, err := json.Marshal(map[string]json.RawMessage{"channel": network, "document": body})
	if err != nil {
		return SendDocumentData{}, err
	}
	return readModel[SendDocumentData](r.transport.send(ctx, "POST", "/documents/json",
		requestOptions{body: payload, headers: headers, contentType: "application/json"}, false))
}

// SendXML sends xml unchanged via channel, using the sender and recipient schemes and identifiers.
// It returns the identifier of the submitted document.
func (r DocumentsResource) SendXML(ctx context.Context, xml []byte, channel Channel, senderScheme IdentifierScheme,
	senderID string, recipientScheme IdentifierScheme, recipientID string,
	options *DocumentsSendXMLOptions) (SendDocumentData, error) {
	if xml == nil {
		return SendDocumentData{}, invalid("xml")
	}
	headers := map[string]string{"Content-Type": "application/xml"}
	if options != nil {
		if err := submissionHeaders(headers, options.IdempotencyKey, options.IdempotencyKeyTtl); err != nil {
			return SendDocumentData{}, err
		}
	}
	for _, field := range []struct{ argument, header, value string }{
		{"channel", "Ecourier-Channel", string(channel)},
		{"senderScheme", "Ecourier-Sender-Scheme", string(senderScheme)},
		{"senderID", "Ecourier-Sender-Id", senderID},
		{"recipientScheme", "Ecourier-Recipient-Scheme", string(recipientScheme)},
		{"recipientID", "Ecourier-Recipient-Id", recipientID},
	} {
		if !headerValue(field.value) {
			return SendDocumentData{}, invalid(field.argument)
		}
		headers[field.header] = field.value
	}
	return readModel[SendDocumentData](r.transport.send(ctx, "POST", "/documents/xml",
		requestOptions{body: xml, headers: headers}, false))
}

// ContentAsXML returns the original XML of document as a stream. The caller closes the stream.
func (r DocumentsResource) ContentAsXML(ctx context.Context, document string) (io.ReadCloser, error) {
	return r.download(ctx, document, "/xml", nil)
}

// DocumentsRenderAsHTMLOptions selects the rendering language.
type DocumentsRenderAsHTMLOptions struct {
	// Locale selects a supported language for the rendition.
	Locale *Locale
}

// RenderAsHTML returns document rendered as HTML using options. The caller closes the stream.
func (r DocumentsResource) RenderAsHTML(ctx context.Context, document string,
	options *DocumentsRenderAsHTMLOptions) (io.ReadCloser, error) {
	var locale *Locale
	if options != nil {
		locale = options.Locale
	}
	return r.download(ctx, document, "/html", locale)
}

// DocumentsRenderAsPDFOptions selects the rendering language.
type DocumentsRenderAsPDFOptions struct {
	// Locale selects a supported language for the rendition.
	Locale *Locale
}

// RenderAsPDF returns document rendered as PDF using options. The caller closes the stream.
func (r DocumentsResource) RenderAsPDF(ctx context.Context, document string,
	options *DocumentsRenderAsPDFOptions) (io.ReadCloser, error) {
	var locale *Locale
	if options != nil {
		locale = options.Locale
	}
	return r.download(ctx, document, "/pdf", locale)
}

// DocumentsMarkDeliveredOptions specifies the delivery acknowledgement.
type DocumentsMarkDeliveredOptions struct {
	// Delivered selects the delivery flag. When omitted, the SDK sends true.
	Delivered *bool
}

// MarkDelivered sets the acknowledgement for document and returns its updated details.
func (r DocumentsResource) MarkDelivered(ctx context.Context, document string,
	options *DocumentsMarkDeliveredOptions) (DocumentData, error) {
	delivered := true
	if options != nil && options.Delivered != nil {
		delivered = *options.Delivered
	}
	path, err := resourcePath("/documents", document, "document", "/delivered")
	if err != nil {
		return DocumentData{}, err
	}
	body := struct {
		Delivered bool `json:"delivered"`
	}{delivered}
	return readModel[DocumentData](resourceRequest(ctx, r.transport, "PATCH", path, body, "delivered"))
}

func (r DocumentsResource) retrieve(ctx context.Context, id, suffix string,
	q url.Values, stream bool) (*exchangeResponse, error) {
	path, err := resourcePath("/documents", id, "document", suffix)
	if err != nil {
		return nil, err
	}
	return r.transport.send(ctx, "GET", path, requestOptions{query: q}, stream)
}

func (r DocumentsResource) download(ctx context.Context, id, suffix string, locale *Locale) (io.ReadCloser, error) {
	q := url.Values{}
	if locale != nil {
		q.Set("locale", string(*locale))
	}
	resp, err := r.retrieve(ctx, id, suffix, q, true)
	if err != nil {
		return nil, err
	}
	return resp.response.Body, nil
}
