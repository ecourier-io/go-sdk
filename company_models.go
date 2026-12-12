package ecourier

import "time"

// CompanyData describes a registered company and its network participants.
type CompanyData struct {
	// ID identifies the company.
	ID string `json:"id"`
	// Name is the registered legal name.
	Name string `json:"name"`
	// Mode selects live or test traffic.
	Mode Mode `json:"mode"`
	// CompanyNo is the company registration number.
	CompanyNo string `json:"company_no"`
	// CreatedAt records when the company was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt records the last update.
	UpdatedAt time.Time `json:"updated_at"`
	// Country identifies the country of registration.
	Country string `json:"country"`
	// Authorisation describes the signing agreement when present.
	Authorisation *CompanyAuthorisationData `json:"authorisation"`
	// Participants lists the company's registered participants.
	Participants []CompanyParticipantData `json:"participants"`
	// WebURL opens the company in the portal.
	WebURL string `json:"web_url"`
}

// CompanyAuthorisationData describes the company's signing agreement.
type CompanyAuthorisationData struct {
	// Signed indicates completion of signing or PDF upload.
	Signed bool `json:"signed"`
	// SignURL opens the unsigned agreement.
	SignURL *string `json:"sign_url"`
	// RedirectURL is the optional destination after signing.
	RedirectURL *string `json:"redirect_url"`
	// Signer identifies the person signing the agreement.
	Signer CompanyAuthorisationSignerData `json:"signer"`
}

// CompanyAuthorisationSignerData identifies the person signing the company's agreement.
type CompanyAuthorisationSignerData struct {
	// FirstName is the signer's given name, up to 255 characters.
	FirstName string `json:"first_name"`
	// LastName is the signer's surname, up to 255 characters.
	LastName string `json:"last_name"`
	// Title is the signer's job title, up to 255 characters.
	Title string `json:"title"`
}

// CompanyParticipantData describes an identifier registered for the company.
type CompanyParticipantData struct {
	// ID identifies this registration.
	ID string `json:"id"`
	// FullIdentifier combines the ICD and the identifier.
	FullIdentifier string `json:"full_identifier"`
	// Scheme identifies the issuing authority.
	Scheme IdentifierScheme `json:"scheme"`
	// SchemeIcd is the ICD code for the scheme.
	SchemeIcd string `json:"scheme_icd"`
	// Identifier is the identifier as registered.
	Identifier string `json:"identifier"`
	// Channels lists the networks carrying this registration.
	Channels []Channel `json:"channels"`
}
