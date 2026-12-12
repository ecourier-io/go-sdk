// Package ecourier sends and receives electronic business documents through eCourier.
package ecourier

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// Client provides access to the eCourier API. Its methods may be used concurrently.
type Client struct {
	// Companies manages company registrations and signing agreements.
	Companies CompaniesResource
	// Documents submits, retrieves and monitors business documents.
	Documents DocumentsResource
	// Participants manages network registrations belonging to companies.
	Participants ParticipantsResource
	// Lookup reads the capabilities a recipient advertises on the network.
	Lookup    LookupResource
	transport *transport
}

// ClientOptions configures a client. Nil timeout pointers select the defaults.
type ClientOptions struct {
	// BaseURL replaces the full API root, including the version path.
	BaseURL string
	// ConnectTimeout limits the connection handshake in time.Duration units. The default is ten seconds.
	ConnectTimeout *time.Duration
	// RequestTimeout limits a request through receipt of its body or stream headers. The default is 100 seconds.
	RequestTimeout *time.Duration
}

// NewClient creates a client for apiKey. Pass nil for options to use the standard API endpoint.
func NewClient(apiKey string, options *ClientOptions) (*Client, error) {
	t, err := newTransport(apiKey, options)
	if err != nil {
		return nil, err
	}
	return &Client{Companies: CompaniesResource{t}, Documents: DocumentsResource{t},
		Participants: ParticipantsResource{t}, Lookup: LookupResource{t}, transport: t}, nil
}

// RequestOptions supplies headers, query parameters, and an optional body to Request.
type RequestOptions struct {
	// Query appends parameters to any query already present in the path.
	Query url.Values
	// Headers adds request headers. The client supplies authorization, host and user agent.
	Headers map[string]string
	// JSON supplies one encoded JSON value, including null. Nil omits it.
	JSON json.RawMessage
	// Body sends the bytes unchanged. Nil omits the body.
	Body []byte
}

// Request sends method to path beneath the API root with options. The caller closes the response body.
func (c *Client) Request(ctx context.Context, method, path string, options *RequestOptions) (*http.Response, error) {
	prepared, err := c.transport.prepareRequest(options)
	if err != nil {
		return nil, err
	}
	return rawResponse(c.transport.send(ctx, method, path, prepared, true))
}
