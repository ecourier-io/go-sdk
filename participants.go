package ecourier

import (
	"context"
	"net/http"
)

// ParticipantsResource manages network registrations for the client's companies.
type ParticipantsResource struct{ transport *transport }

// ParticipantsListOptions filters network registrations.
type ParticipantsListOptions struct {
	// CompanyID filters by owning company.
	CompanyID []string
	// Scheme filters by identifier authority.
	Scheme []IdentifierScheme
	// Channel filters by network.
	Channel []Channel
	// PerPage selects a page size from 1 to 100. The default is 25.
	PerPage *int
}

// List returns a paginator for registrations matching options. Requests begin on iteration or Page.
func (r ParticipantsResource) List(ctx context.Context, options *ParticipantsListOptions) *Paginator[ParticipantData] {
	if options == nil {
		options = &ParticipantsListOptions{}
	}
	q := pageParams(options.PerPage)
	filter(q, "company_id", options.CompanyID)
	filter(q, "scheme", options.Scheme)
	filter(q, "channel", options.Channel)
	return list[ParticipantData](ctx, r.transport, "/participants", q)
}

// Find returns the network registration identified by participant.
func (r ParticipantsResource) Find(ctx context.Context, participant string) (ParticipantData, error) {
	return readModel[ParticipantData](r.details(ctx, participant, false))
}

// Get returns the HTTP response for Find. The caller closes the response body.
func (r ParticipantsResource) Get(ctx context.Context, participant string) (*http.Response, error) {
	return rawResponse(r.details(ctx, participant, true))
}

func (r ParticipantsResource) details(ctx context.Context, participant string, stream bool) (*exchangeResponse, error) {
	path, err := resourcePath("/participants",
		participant, "participant", "")
	if err != nil {
		return nil, err
	}
	return r.transport.send(ctx, "GET", path, requestOptions{}, stream)
}

// Create registers participant and returns the resulting network registration.
func (r ParticipantsResource) Create(ctx context.Context, participant CreateParticipantData) (ParticipantData, error) {
	return readModel[ParticipantData](resourceRequest(ctx, r.transport, "POST", "/participants",
		participant, "participant"))
}

// Update applies data to participant and returns the updated registration.
func (r ParticipantsResource) Update(ctx context.Context, participant string,
	data UpdateParticipantData) (ParticipantData, error) {
	return readModel[ParticipantData](resourceChange(ctx, r.transport, "PATCH", "/participants", participant, data))
}

// Delete removes the registration identified by participant and returns any API error.
func (r ParticipantsResource) Delete(ctx context.Context, participant string) error {
	_, err := resourceChange(ctx, r.transport, "DELETE", "/participants", participant, nil)
	return err
}
