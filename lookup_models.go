package ecourier

// ParticipantLookupData describes a participant and the documents it can receive.
type ParticipantLookupData struct {
	// Channel identifies the network queried.
	Channel Channel `json:"channel"`
	// Mode selects live or test traffic.
	Mode Mode `json:"mode"`
	// EntityName is the name on the business card.
	EntityName *string `json:"entityName"`
	// Country is the country on the business card.
	Country *string `json:"country"`
	// RegistrationDate gives the registration date when available.
	RegistrationDate *string `json:"registrationDate"`
	// OrgNo is the organisation number.
	OrgNo *string `json:"orgNo"`
	// RegistryURL links to the directory entry.
	RegistryURL string `json:"registryUrl"`
	// GeoInfo gives free text about the participant's location.
	GeoInfo *string `json:"geoInfo"`
	// AdditionalInfo gives other information on the business card.
	AdditionalInfo *string `json:"additionalInfo"`
	// Websites lists websites published by the participant.
	Websites []string `json:"websites"`
	// Contacts lists the business card's contacts.
	Contacts []ParticipantLookupContactData `json:"contacts"`
	// DocumentTypes lists registered document types and profiles.
	DocumentTypes []ParticipantLookupDocumentTypeData `json:"documentTypes"`
}

// ParticipantLookupContactData describes a contact on a network business card.
type ParticipantLookupContactData struct {
	// Type is the contact type exactly as supplied on the business card.
	Type *string `json:"type"`
	// Name is the contact's name on the card.
	Name *string `json:"name"`
	// PhoneNumber is the telephone number on the card.
	PhoneNumber *string `json:"phoneNumber"`
	// Email is the email address on the card.
	Email *string `json:"email"`
}

// ParticipantLookupDocumentTypeData describes one registered document type.
type ParticipantLookupDocumentTypeData struct {
	// ID is the document type identifier in the registry.
	ID string `json:"id"`
	// Type classifies the business transaction.
	Type DocumentType `json:"type"`
	// Name gives the document type's display name when recognized.
	Name *string `json:"name"`
	// Profiles lists the business processes for the document type.
	Profiles []ParticipantLookupProfileData `json:"profiles"`
}

// ParticipantLookupProfileData describes a registered business process.
type ParticipantLookupProfileData struct {
	// ID is the profile's network identifier.
	ID string `json:"id"`
	// Name is the profile name when recognized.
	Name *string `json:"name"`
	// Supported reports whether eCourier supports this profile.
	Supported bool `json:"supported"`
}
