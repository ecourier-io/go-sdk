package ecourier

// CompanyListItemData summarizes a company in a page of registrations.
type CompanyListItemData struct {
	// ID identifies the company.
	ID string `json:"id"`
	// Name is the registered legal name.
	Name string `json:"name"`
	// Country identifies the country of registration.
	Country string `json:"country"`
	// CompanyNo is the registration number.
	CompanyNo string `json:"company_no"`
	// WebURL opens the company in the portal.
	WebURL string `json:"web_url"`
}

// CreateCompanyData registers a company in the API key's mode.
type CreateCompanyData struct {
	// Name is the legal name, up to 255 characters.
	Name string `json:"name"`
	// Country is the two-letter country of registration.
	Country string `json:"country"`
	// CompanyNo is the registration number, up to 255 characters.
	CompanyNo string `json:"company_no"`
	// Signer identifies the signer required for the standard signing flow.
	Signer NullOr[CompanyAuthorisationSignerData] `json:"signer" optional:"yes"`
	// RedirectURL is an HTTPS destination after signing, up to 2048 characters.
	RedirectURL NullOr[string] `json:"redirect_url" optional:"yes"`
}

// UpdateCompanyData updates the legal name of a company.
type UpdateCompanyData struct {
	// Name is the new legal name, up to 255 characters.
	Name string `json:"name"`
}

// SubmitAuthorisationPDFData uploads a signed authorisation in the custom signing flow.
type SubmitAuthorisationPDFData struct {
	// PDF holds the signed agreement, up to 1 MB.
	PDF []byte `json:"pdf"`
	// Signer identifies the person who signed.
	Signer CompanyAuthorisationSignerData `json:"signer"`
}
