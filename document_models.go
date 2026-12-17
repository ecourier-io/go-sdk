package ecourier

import "time"

// DocumentData contains the routing, processing and delivery history of a document.
type DocumentData struct {
	// ID identifies the document.
	ID string `json:"id"`
	// Status describes its current processing state.
	Status DocumentStatus `json:"status"`
	// Channel identifies the delivery network.
	Channel Channel `json:"channel"`
	// Mode selects live or test traffic.
	Mode Mode `json:"mode"`
	// Direction identifies an incoming or outgoing document.
	Direction Direction `json:"direction"`
	// Type classifies the business transaction.
	Type DocumentType `json:"type"`
	// SubmissionFormat identifies the original format.
	SubmissionFormat SubmissionFormat `json:"submission_format"`
	// Sender identifies the sending participant.
	Sender DocumentParticipantData `json:"sender"`
	// Recipient identifies the receiving participant.
	Recipient DocumentParticipantData `json:"recipient"`
	// LatestE2eMessageUUID is the most recent end-to-end message identifier.
	LatestE2eMessageUUID *string `json:"latest_e2e_message_uuid"`
	// LatestE2eTransmissionID identifies the latest transmission.
	LatestE2eTransmissionID *string `json:"latest_e2e_transmission_id"`
	// Company identifies the associated company when available.
	Company *DocumentCompanyData `json:"company"`
	// WebURL opens the document in the portal.
	WebURL string `json:"web_url"`
	// CreatedAt records when the document was created.
	CreatedAt time.Time `json:"created_at"`
	// TransmittedAt records when the document was transmitted.
	TransmittedAt *time.Time `json:"transmitted_at"`
	// Ubl holds the identifiers extracted from the business document.
	Ubl DocumentUblData `json:"ubl"`
	// Validation describes the result of validating the document.
	Validation DocumentValidationData `json:"validation"`
	// Attempts lists the delivery attempts.
	Attempts []DocumentAttemptData `json:"attempts"`
}

// DocumentListUblData holds identifiers extracted from a listed document.
type DocumentListUblData struct {
	// ID is the business document number, if present.
	ID *string `json:"id"`
	// UUID is the business document UUID, if present.
	UUID *string `json:"uuid"`
}

// DocumentListItemData summarizes a document in list results.
type DocumentListItemData struct {
	// ID identifies the document.
	ID string `json:"id"`
	// Status describes its processing state.
	Status DocumentStatus `json:"status"`
	// Channel identifies the network.
	Channel Channel `json:"channel"`
	// Direction identifies incoming or outgoing traffic.
	Direction Direction `json:"direction"`
	// Type classifies the business transaction.
	Type DocumentType `json:"type"`
	// CreatedAt records when the document was created.
	CreatedAt time.Time `json:"created_at"`
	// Company identifies the associated company when available.
	Company *DocumentCompanyData `json:"company"`
	// Ubl holds the identifiers in the business document.
	Ubl DocumentListUblData `json:"ubl"`
	// WebURL opens the document in the portal.
	WebURL string `json:"web_url"`
}

// DocumentParticipantData identifies one endpoint of a routed document.
type DocumentParticipantData struct {
	// FullIdentifier combines the scheme ICD with the identifier.
	FullIdentifier string `json:"full_identifier"`
	// Scheme identifies the registration authority.
	Scheme IdentifierScheme `json:"scheme"`
	// SchemeIcd is the authority's ICD code.
	SchemeIcd string `json:"scheme_icd"`
	// Identifier is the participant identifier.
	Identifier string `json:"identifier"`
}

// DocumentCompanyData identifies a company associated with a document.
type DocumentCompanyData struct {
	// ID identifies the registration.
	ID string `json:"id"`
	// Name is the registered company name.
	Name string `json:"name"`
}

// DocumentAttemptData records one attempt to deliver a document.
type DocumentAttemptData struct {
	// Status describes the outcome of this attempt.
	Status DocumentAttemptStatus `json:"status"`
	// ErrorMessage describes a failed delivery when available.
	ErrorMessage *string `json:"error_message"`
	// E2eMessageUUID identifies the end-to-end message.
	E2eMessageUUID string `json:"e2e_message_uuid"`
	// E2eTransmissionID identifies the transmission when available.
	E2eTransmissionID *string `json:"e2e_transmission_id"`
	// CreatedAt is the time of this attempt.
	CreatedAt time.Time `json:"created_at"`
}

// DocumentUblData contains identifiers extracted from the UBL payload.
type DocumentUblData struct {
	// ID is the document number.
	ID *string `json:"id"`
	// UUID is the document UUID as received.
	UUID *string `json:"uuid"`
	// ProfileID identifies the business process.
	ProfileID *string `json:"profile_id"`
	// CustomizationID identifies the document customization.
	CustomizationID *string `json:"customization_id"`
}

// DocumentValidationData collects validation results for the document.
type DocumentValidationData struct {
	// Errors lists issues that prevent successful validation.
	Errors []DocumentValidationIssueData `json:"errors"`
	// Warnings lists advisory issues.
	Warnings []DocumentValidationIssueData `json:"warnings"`
}

// DocumentValidationIssueData describes an issue found during validation.
type DocumentValidationIssueData struct {
	// Code identifies the validation rule.
	Code *string `json:"code"`
	// Message explains the issue.
	Message string `json:"message"`
	// Location identifies the affected location in the document.
	Location *string `json:"location"`
}

// SendDocumentData identifies a newly submitted document.
type SendDocumentData struct {
	// ID is the identifier used to retrieve the document.
	ID string `json:"id"`
}
