package ecourier

import (
	"context"
	"net/http"
)

// LookupResource reads network directory capabilities.
type LookupResource struct{ transport *transport }

// FindParticipant returns the capabilities and business card for participantID in scheme on channel.
func (r LookupResource) FindParticipant(ctx context.Context, channel Channel, scheme IdentifierScheme,
	participantID string) (ParticipantLookupData, error) {
	return readModel[ParticipantLookupData](r.lookup(ctx, channel, scheme, participantID, false))
}

// Get returns the HTTP response for FindParticipant. The caller closes the response body.
func (r LookupResource) Get(ctx context.Context, channel Channel, scheme IdentifierScheme,
	participantID string) (*http.Response, error) {
	return rawResponse(r.lookup(ctx, channel, scheme, participantID, true))
}

func (r LookupResource) lookup(ctx context.Context, ch Channel, scheme IdentifierScheme,
	id string, stream bool) (*exchangeResponse, error) {
	path := "/lookup/participants"
	for _, part := range []struct{ name, value string }{{"channel", string(ch)},
		{"scheme", string(scheme)}, {"participantID", id}} {
		s, err := segment(part.value, part.name)
		if err != nil {
			return nil, err
		}
		path += "/" + s
	}
	return r.transport.send(ctx, "GET", path, requestOptions{}, stream)
}
