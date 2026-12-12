package ecourier

// InvoiceDocumentData describes an invoice or credit note for JSON submission.
type InvoiceDocumentData struct {
	// Type selects invoice or credit note.
	Type InvoiceDocumentType `json:"type"`
	// ID is the document number, up to 30 characters.
	ID string `json:"id"`
	// UUID is the optional document UUID as supplied.
	UUID NullOr[string] `json:"uuid" optional:"yes"`
	// IssueDate is the issue date in YYYY-MM-DD form.
	IssueDate string `json:"issue_date"`
	// DueDate is the due date in YYYY-MM-DD form.
	DueDate NullOr[string] `json:"due_date" optional:"yes"`
	// InvoiceDocumentReferences identifies related invoices.
	InvoiceDocumentReferences NullOr[[]InvoiceDocumentReferenceData] `json:"invoice_document_references" optional:"yes"`
	// OrderReference is the buyer's order identifier, up to 100 characters.
	OrderReference NullOr[string] `json:"order_reference" optional:"yes"`
	// Currency selects the currency of monetary amounts.
	Currency Currency `json:"currency"`
	// Supplier identifies the supplying party.
	Supplier InvoicePartyData `json:"supplier"`
	// Customer identifies the buying party.
	Customer InvoicePartyData `json:"customer"`
	// Lines contains at least one invoice line.
	Lines []InvoiceLineData `json:"lines"`
	// Payment supplies payment instructions.
	Payment *InvoicePaymentData `json:"payment" optional:"yes"`
	// Totals gives the amounts for the entire document.
	Totals InvoiceTotalsData `json:"totals"`
}

// InvoiceDocumentReferenceData refers to an earlier invoice.
type InvoiceDocumentReferenceData struct {
	// ID is the referenced invoice number, up to 100 characters.
	ID string `json:"id"`
	// IssueDate is its issue date in YYYY-MM-DD form.
	IssueDate NullOr[string] `json:"issue_date" optional:"yes"`
}

// InvoicePartyData identifies a supplier or customer.
type InvoicePartyData struct {
	// Participant identifies the party on the network.
	Participant ParticipantIdentifier `json:"participant"`
	// Name is the legal name, up to 200 characters.
	Name string `json:"name"`
	// SimplifiedAddress gives the party's postal address.
	SimplifiedAddress SimplifiedAddressData `json:"simplified_address"`
	// RegistrationNumber is a registration number of up to 50 characters.
	RegistrationNumber NullOr[string] `json:"registration_number" optional:"yes"`
	// VatID is the VAT identifier, up to 50 characters.
	VatID NullOr[string] `json:"vat_id" optional:"yes"`
	// Contact gives the party's contact details.
	Contact NullOr[InvoiceContactData] `json:"contact" optional:"yes"`
}

// ParticipantIdentifier combines an identifier with its issuing scheme.
type ParticipantIdentifier struct {
	// Scheme identifies the issuing authority.
	Scheme IdentifierScheme `json:"scheme"`
	// ID is the identifier in that scheme, up to 50 characters.
	ID string `json:"id"`
}

// SimplifiedAddressData describes a party's postal address.
type SimplifiedAddressData struct {
	// StreetName gives the street and number, up to 200 characters.
	StreetName string `json:"street_name"`
	// City names the city, up to 100 characters.
	City string `json:"city"`
	// PostalCode is the postal code, up to 20 characters.
	PostalCode string `json:"postal_code"`
	// Country is the two-letter country code.
	Country string `json:"country"`
}

// InvoiceContactData gives contact details for an invoice party.
type InvoiceContactData struct {
	// Name identifies the contact, up to 200 characters.
	Name NullOr[string] `json:"name" optional:"yes"`
	// Email gives the email address, up to 200 characters.
	Email NullOr[string] `json:"email" optional:"yes"`
	// Phone gives the telephone number, up to 50 characters.
	Phone NullOr[string] `json:"phone" optional:"yes"`
}

// InvoiceLineData describes an individual item or service.
type InvoiceLineData struct {
	// ID identifies the line, up to 100 characters.
	ID string `json:"id"`
	// Name describes the item, up to 200 characters.
	Name string `json:"name"`
	// Description gives a longer description, up to 1000 characters.
	Description NullOr[string] `json:"description" optional:"yes"`
	// Quantity is a signed decimal string of up to 50 characters.
	Quantity NullOr[string] `json:"quantity" optional:"yes"`
	// UnitCode identifies the unit of measure, up to 10 characters.
	UnitCode *string `json:"unit_code" optional:"yes"`
	// UnitPrice is a signed decimal string of up to 50 characters.
	UnitPrice NullOr[string] `json:"unit_price" optional:"yes"`
	// LineTotal is a signed decimal string of up to 50 characters.
	LineTotal NullOr[string] `json:"line_total" optional:"yes"`
	// TaxCategory supplies the line's tax treatment.
	TaxCategory NullOr[InvoiceTaxCategoryData] `json:"tax_category" optional:"yes"`
	// ItemID is a global trade item number of 8, 12, 13 or 14 digits.
	ItemID NullOr[string] `json:"item_id" optional:"yes"`
	// SellersItemID is the seller's item identifier, up to 100 characters.
	SellersItemID NullOr[string] `json:"sellers_item_id" optional:"yes"`
	// BuyersItemID is the buyer's item identifier, up to 100 characters.
	BuyersItemID NullOr[string] `json:"buyers_item_id" optional:"yes"`
}

// InvoiceTaxCategoryData describes how tax applies to an invoice line.
type InvoiceTaxCategoryData struct {
	// Code selects the tax category.
	Code TaxCategoryCode `json:"code"`
	// Percent is a decimal rate from 0 to 100. S, AA, L and M require a positive rate, other codes zero.
	Percent NullOr[string] `json:"percent" optional:"yes"`
	// ExemptionReason describes the exemption, up to 500 characters.
	ExemptionReason NullOr[string] `json:"exemption_reason" optional:"yes"`
	// TaxAmount is a signed decimal string of up to 50 characters.
	TaxAmount NullOr[string] `json:"tax_amount" optional:"yes"`
}

// InvoicePaymentData describes how to settle the invoice.
type InvoicePaymentData struct {
	// PaymentMeans supplies payment methods.
	PaymentMeans NullOr[[]InvoicePaymentMeansData] `json:"payment_means" optional:"yes"`
	// PaymentTermsNote gives the payment terms, up to 1000 characters.
	PaymentTermsNote NullOr[string] `json:"payment_terms_note" optional:"yes"`
}

// InvoicePaymentMeansData describes an individual payment instruction.
type InvoicePaymentMeansData struct {
	// ID identifies this instruction with a sequence number up to 100.
	ID NullOr[int] `json:"id" optional:"yes"`
	// Code identifies the method of payment.
	Code PaymentMeansCode `json:"code"`
	// Account identifies the payment account.
	Account InvoicePaymentAccountData `json:"account"`
	// RemittanceText gives the payment reference, up to 200 characters.
	RemittanceText NullOr[string] `json:"remittance_text" optional:"yes"`
}

// InvoicePaymentAccountData identifies a payment account.
type InvoicePaymentAccountData struct {
	// ID is the account identifier, up to 100 characters.
	ID string `json:"id"`
	// Scheme selects the numbering scheme.
	Scheme AccountSchemeID `json:"scheme"`
	// BankID identifies the bank, up to 100 characters.
	BankID NullOr[string] `json:"bank_id" optional:"yes"`
	// BankName names the bank, up to 200 characters.
	BankName NullOr[string] `json:"bank_name" optional:"yes"`
}

// InvoiceTotalsData gives the invoice amounts in its stated currency.
type InvoiceTotalsData struct {
	// SubtotalAmount is the subtotal as a signed decimal string of up to 50 characters.
	SubtotalAmount string `json:"subtotal_amount"`
	// TaxAmount is the tax as a signed decimal string of up to 50 characters.
	TaxAmount string `json:"tax_amount"`
	// TotalAmount is the final amount as a signed decimal string of up to 50 characters.
	TotalAmount string `json:"total_amount"`
}
