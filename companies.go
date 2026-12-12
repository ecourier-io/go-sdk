package ecourier

import (
	"context"
	"net/http"
	"strconv"
)

// CompaniesResource manages the companies associated with the API key.
type CompaniesResource struct{ transport *transport }

// CompaniesListOptions filters companies. Each slice accepts one or several values.
type CompaniesListOptions struct {
	// Channel filters by network.
	Channel []Channel
	// CompanyNo filters by registration number.
	CompanyNo []string
	// Country filters by country code.
	Country []string
	// Name filters by legal name.
	Name []string
	// Signed filters by signing completion.
	Signed *bool
	// PerPage selects the page size, from 1 to 100. The default is 25.
	PerPage *int
}

// List returns a paginator for companies matching options. It sends its first request on iteration or Page.
func (r CompaniesResource) List(ctx context.Context, options *CompaniesListOptions) *Paginator[CompanyListItemData] {
	if options == nil {
		options = &CompaniesListOptions{}
	}
	q := pageParams(options.PerPage)
	filter(q, "channel", options.Channel)
	filter(q, "company_no", options.CompanyNo)
	filter(q, "country", options.Country)
	filter(q, "name", options.Name)
	if options.Signed != nil {
		q.Set("filter[signed]", strconv.FormatBool(*options.Signed))
	}
	return list[CompanyListItemData](ctx, r.transport, "/companies", q)
}

// Find returns registration and authorisation details for the company identified by company.
func (r CompaniesResource) Find(ctx context.Context, company string) (CompanyData, error) {
	return readModel[CompanyData](r.details(ctx, company, false))
}

// Get returns the HTTP response for Find. The caller closes its body.
func (r CompaniesResource) Get(ctx context.Context, company string) (*http.Response, error) {
	return rawResponse(r.details(ctx, company, true))
}

func (r CompaniesResource) details(ctx context.Context, company string, stream bool) (*exchangeResponse, error) {
	id, err := segment(company, "company")
	if err != nil {
		return nil, err
	}
	return r.transport.send(ctx, "GET", "/companies/"+id, requestOptions{}, stream)
}

// Create registers company and returns the registration and signing details.
func (r CompaniesResource) Create(ctx context.Context, company CreateCompanyData) (CompanyData, error) {
	return readModel[CompanyData](resourceRequest(ctx, r.transport, "POST", "/companies", company, "company"))
}

// Update applies data to company and returns the updated registration.
func (r CompaniesResource) Update(ctx context.Context, company string, data UpdateCompanyData) (CompanyData, error) {
	return readModel[CompanyData](resourceChange(ctx, r.transport, "PATCH", "/companies", company, data))
}

// SubmitAuthorisationPDF uploads the signed agreement in data for company and returns the updated registration.
func (r CompaniesResource) SubmitAuthorisationPDF(ctx context.Context, company string,
	data SubmitAuthorisationPDFData) (CompanyData, error) {
	path, err := resourcePath("/companies", company, "company", "/authorisation/pdf")
	if err != nil {
		return CompanyData{}, err
	}
	options, err := agreementForm(data)
	if err != nil {
		return CompanyData{}, err
	}
	return readModel[CompanyData](r.transport.send(ctx, "POST", path, options, false))
}

// Delete removes company by its identifier and returns any API error.
func (r CompaniesResource) Delete(ctx context.Context, company string) error {
	_, err := resourceChange(ctx, r.transport, "DELETE", "/companies", company, nil)
	return err
}
