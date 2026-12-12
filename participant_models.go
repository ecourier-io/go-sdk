package ecourier

import "time"

// ParticipantData describes a company's network registration.
type ParticipantData struct {
	// ID identifies the registration.
	ID string `json:"id"`
	// Company identifies the registered company.
	Company ParticipantCompanyData `json:"company"`
	// CapabilitySet selects the advertised capabilities.
	CapabilitySet *ParticipantCapabilitySetData `json:"capability_set"`
	// Mode selects live or test traffic.
	Mode Mode `json:"mode"`
	// Scheme identifies the registration authority.
	Scheme IdentifierScheme `json:"scheme"`
	// SchemeIcd is the identifier scheme's ICD.
	SchemeIcd string `json:"scheme_icd"`
	// Identifier is the identifier within its scheme.
	Identifier string `json:"identifier"`
	// FullIdentifier combines scheme and identifier.
	FullIdentifier string `json:"full_identifier"`
	// Channels lists the networks on which the participant is registered.
	Channels []Channel `json:"channels"`
	// CreatedAt records when the participant was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt records the last update.
	UpdatedAt time.Time `json:"updated_at"`
	// WebURL opens the participant in the portal.
	WebURL string `json:"web_url"`
}

// ParticipantCompanyData identifies the company that owns a registration.
type ParticipantCompanyData struct {
	// ID identifies the company.
	ID string `json:"id"`
	// Name is the company's legal name.
	Name string `json:"name"`
}

// ParticipantCapabilitySetData identifies the capabilities advertised by the registration.
type ParticipantCapabilitySetData struct {
	// ID identifies the capability set.
	ID string `json:"id"`
	// Name is the capability set's display name.
	Name string `json:"name"`
}

// CreateParticipantData registers a company's identifier on one or more channels.
type CreateParticipantData struct {
	// CompanyID identifies the owning company.
	CompanyID string `json:"company_id"`
	// Scheme identifies the registration authority.
	Scheme IdentifierScheme `json:"scheme"`
	// Identifier gives the participant identifier, up to 50 characters.
	Identifier NullOr[string] `json:"identifier" optional:"yes"`
	// Channels lists at least one network.
	Channels []Channel `json:"channels"`
	// CapabilitySetID selects the capabilities advertised.
	CapabilitySetID NullOr[string] `json:"capability_set_id" optional:"yes"`
}

// UpdateParticipantData changes a registration's channels or capability set.
type UpdateParticipantData struct {
	// Channels replaces the channels with at least one network if supplied.
	Channels *[]Channel `json:"channels" optional:"yes"`
	// CapabilitySetID selects a capability set. Null restores the default.
	CapabilitySetID NullOr[string] `json:"capability_set_id" optional:"yes"`
}
