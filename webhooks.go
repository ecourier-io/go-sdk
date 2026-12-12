package ecourier

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"time"
)

// VerifyWebhookSignature verifies the exact body against the Signature header using secret.
// Pass the result of Header.Get directly. A missing signature or empty secret fails verification.
func VerifyWebhookSignature(body []byte, signature, secret string) bool {
	if secret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// WebhookEvent is a parsed delivery. Use a type switch to access its envelope and payload.
type WebhookEvent interface{ webhookEvent() }

// WebhookEventType classifies a webhook delivery.
type WebhookEventType string

const (
	// WebhookEventTypeDocumentSendCreated identifies Document.Send.Created.
	WebhookEventTypeDocumentSendCreated WebhookEventType = "Document.Send.Created"
	// WebhookEventTypeDocumentSendDelivered identifies Document.Send.Delivered.
	WebhookEventTypeDocumentSendDelivered WebhookEventType = "Document.Send.Delivered"
	// WebhookEventTypeDocumentSendFailed identifies Document.Send.Failed.
	WebhookEventTypeDocumentSendFailed WebhookEventType = "Document.Send.Failed"
	// WebhookEventTypeDocumentReceiveCreated identifies Document.Receive.Created.
	WebhookEventTypeDocumentReceiveCreated WebhookEventType = "Document.Receive.Created"
	// WebhookEventTypeDocumentReceiveReady identifies Document.Receive.Ready.
	WebhookEventTypeDocumentReceiveReady WebhookEventType = "Document.Receive.Ready"
	// WebhookEventTypeDocumentReceiveDelivered identifies Document.Receive.Delivered.
	WebhookEventTypeDocumentReceiveDelivered WebhookEventType = "Document.Receive.Delivered"
	// WebhookEventTypeUnknown identifies Unknown.
	WebhookEventTypeUnknown WebhookEventType = "Unknown"
)

// DocumentWebhook carries a document snapshot. A field can be empty in an event older than that field.
type DocumentWebhook struct {
	// EventID identifies a delivery for deduplication.
	EventID string `json:"event_id"`
	// Event classifies this event.
	Event WebhookEventType `json:"event"`
	// OccurredAt records when the event occurred.
	OccurredAt time.Time `json:"occurred_at"`
	// Version identifies the webhook format version.
	Version int `json:"version"`
	// TeamID identifies the team that owns the event.
	TeamID string `json:"team_id"`
	// Mode selects live or test traffic.
	Mode Mode `json:"mode"`
	// CompanyID identifies the associated company when available.
	CompanyID *string `json:"company_id"`
	// Document is the document as it stood when the event occurred.
	Document DocumentData `json:"document"`
}

func (*DocumentWebhook) webhookEvent() {}

// UnknownWebhook preserves the payload of a delivery whose event type is unknown.
type UnknownWebhook struct {
	// EventID identifies a delivery for deduplication.
	EventID string `json:"event_id"`
	// Event classifies this event.
	Event WebhookEventType `json:"event"`
	// OccurredAt records when the event occurred.
	OccurredAt time.Time `json:"occurred_at"`
	// Version identifies the webhook format version.
	Version int `json:"version"`
	// TeamID identifies the team that owns the event.
	TeamID string `json:"team_id"`
	// Mode selects live or test traffic.
	Mode Mode `json:"mode"`
	// CompanyID identifies the associated company when available.
	CompanyID *string `json:"company_id"`
	// EventName is the event type exactly as delivered.
	EventName string `json:"eventName"`
	// Payload preserves the original JSON value, or nil when absent.
	Payload json.RawMessage `json:"payload"`
}

func (*UnknownWebhook) webhookEvent() {}

type webhookEnvelope struct {
	EventID    string           `json:"event_id"`
	Event      WebhookEventType `json:"event"`
	OccurredAt time.Time        `json:"occurred_at"`
	Version    int              `json:"version"`
	TeamID     string           `json:"team_id"`
	Mode       Mode             `json:"mode"`
	CompanyID  *string          `json:"company_id"`
}

// ParseWebhookEvent returns a DocumentWebhook or UnknownWebhook from the raw body.
// Verify the signature before parsing and use the event ID to deduplicate deliveries.
func ParseWebhookEvent(body []byte) (WebhookEvent, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || fields == nil {
		return nil, invalid("body")
	}
	envelope, err := readEnvelope(fields)
	if err != nil {
		return nil, err
	}
	if !documentEvent(envelope.Event) {
		return &UnknownWebhook{EventID: envelope.EventID, Event: WebhookEventTypeUnknown,
			OccurredAt: envelope.OccurredAt, Version: envelope.Version, TeamID: envelope.TeamID,
			Mode: envelope.Mode, CompanyID: envelope.CompanyID, EventName: string(envelope.Event),
			Payload: fields["payload"]}, nil
	}
	return readDocumentWebhook(envelope, fields["payload"])
}

func readEnvelope(fields map[string]json.RawMessage) (webhookEnvelope, error) {
	var envelope webhookEnvelope
	// All other envelope fields can be absent on older deliveries.
	for _, name := range []string{"event", "event_id"} {
		if len(fields[name]) == 0 {
			return envelope, invalid("body." + name)
		}
	}
	r := reader{webhook: true}
	err := r.object(fields, reflect.ValueOf(&envelope).Elem())
	if err != nil {
		return envelope, webhookFieldError(err)
	}
	return envelope, nil
}

func webhookFieldError(err error) error {
	switch field := err.(type) {
	case *MissingResponseFieldError:
		return invalid("body." + field.Field)
	case *InvalidResponseFieldError:
		return invalid("body." + field.Field)
	default:
		return invalid("body")
	}
}

func readDocumentWebhook(envelope webhookEnvelope, raw json.RawMessage) (*DocumentWebhook, error) {
	var payload map[string]json.RawMessage
	if json.Unmarshal(raw, &payload) != nil {
		return nil, invalid("body.payload")
	}
	event := &DocumentWebhook{EventID: envelope.EventID, Event: envelope.Event,
		OccurredAt: envelope.OccurredAt, Version: envelope.Version, TeamID: envelope.TeamID,
		Mode: envelope.Mode, CompanyID: envelope.CompanyID}
	dest := reflect.ValueOf(&event.Document).Elem()
	if err := decodeModel(payload["document"], dest, reader{webhook: true}); err != nil {
		return nil, invalid("body.payload.document")
	}
	return event, nil
}

func documentEvent(event WebhookEventType) bool {
	switch event {
	case WebhookEventTypeDocumentSendCreated, WebhookEventTypeDocumentSendDelivered, WebhookEventTypeDocumentSendFailed,
		WebhookEventTypeDocumentReceiveCreated, WebhookEventTypeDocumentReceiveReady,
		WebhookEventTypeDocumentReceiveDelivered:
		return true
	}
	return false
}
