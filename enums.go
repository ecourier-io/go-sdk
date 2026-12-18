package ecourier

// Channel identifies the network carrying a document.
type Channel string

const (
	// ChannelPeppol identifies Peppol.
	ChannelPeppol Channel = "Peppol"
	// ChannelNemHandel identifies NemHandel.
	ChannelNemHandel Channel = "NemHandel"
)

// Mode selects the live or test network.
type Mode string

const (
	// ModeLive identifies Live.
	ModeLive Mode = "Live"
	// ModeTest identifies Test.
	ModeTest Mode = "Test"
)

// IdentifierScheme identifies the authority responsible for a participant identifier.
type IdentifierScheme string

const (
	// IdentifierSchemeDUNS identifies DUNS.
	IdentifierSchemeDUNS IdentifierScheme = "DUNS"
	// IdentifierSchemeEUNAL identifies EU:NAL.
	IdentifierSchemeEUNAL IdentifierScheme = "EU:NAL"
	// IdentifierSchemeEUREID identifies EU:REID.
	IdentifierSchemeEUREID IdentifierScheme = "EU:REID"
	// IdentifierSchemeEUVAT identifies EU:VAT.
	IdentifierSchemeEUVAT IdentifierScheme = "EU:VAT"
	// IdentifierSchemeGLN identifies GLN.
	IdentifierSchemeGLN IdentifierScheme = "GLN"
	// IdentifierSchemeGS1 identifies GS1.
	IdentifierSchemeGS1 IdentifierScheme = "GS1"
	// IdentifierSchemeIBAN identifies IBAN.
	IdentifierSchemeIBAN IdentifierScheme = "IBAN"
	// IdentifierSchemeLEI identifies LEI.
	IdentifierSchemeLEI IdentifierScheme = "LEI"
	// IdentifierSchemeSPIS identifies SPIS.
	IdentifierSchemeSPIS IdentifierScheme = "SPIS"
	// IdentifierSchemeUBLBE identifies UBLBE.
	IdentifierSchemeUBLBE IdentifierScheme = "UBLBE"
	// IdentifierSchemeADVAT identifies AD:VAT.
	IdentifierSchemeADVAT IdentifierScheme = "AD:VAT"
	// IdentifierSchemeAETIN identifies AE:TIN.
	IdentifierSchemeAETIN IdentifierScheme = "AE:TIN"
	// IdentifierSchemeALVAT identifies AL:VAT.
	IdentifierSchemeALVAT IdentifierScheme = "AL:VAT"
	// IdentifierSchemeATCID identifies AT:CID.
	IdentifierSchemeATCID IdentifierScheme = "AT:CID"
	// IdentifierSchemeATGOV identifies AT:GOV.
	IdentifierSchemeATGOV IdentifierScheme = "AT:GOV"
	// IdentifierSchemeATKUR identifies AT:KUR.
	IdentifierSchemeATKUR IdentifierScheme = "AT:KUR"
	// IdentifierSchemeATVAT identifies AT:VAT.
	IdentifierSchemeATVAT IdentifierScheme = "AT:VAT"
	// IdentifierSchemeAUABN identifies AU:ABN.
	IdentifierSchemeAUABN IdentifierScheme = "AU:ABN"
	// IdentifierSchemeBAVAT identifies BA:VAT.
	IdentifierSchemeBAVAT IdentifierScheme = "BA:VAT"
	// IdentifierSchemeBEEN identifies BE:EN.
	IdentifierSchemeBEEN IdentifierScheme = "BE:EN"
	// IdentifierSchemeBEVAT identifies BE:VAT.
	IdentifierSchemeBEVAT IdentifierScheme = "BE:VAT"
	// IdentifierSchemeBGVAT identifies BG:VAT.
	IdentifierSchemeBGVAT IdentifierScheme = "BG:VAT"
	// IdentifierSchemeCHUIDB identifies CH:UIDB.
	IdentifierSchemeCHUIDB IdentifierScheme = "CH:UIDB"
	// IdentifierSchemeCHVAT identifies CH:VAT.
	IdentifierSchemeCHVAT IdentifierScheme = "CH:VAT"
	// IdentifierSchemeCYVAT identifies CY:VAT.
	IdentifierSchemeCYVAT IdentifierScheme = "CY:VAT"
	// IdentifierSchemeCZVAT identifies CZ:VAT.
	IdentifierSchemeCZVAT IdentifierScheme = "CZ:VAT"
	// IdentifierSchemeDEGEBA identifies DE:GEBA.
	IdentifierSchemeDEGEBA IdentifierScheme = "DE:GEBA"
	// IdentifierSchemeDELWID identifies DE:LWID.
	IdentifierSchemeDELWID IdentifierScheme = "DE:LWID"
	// IdentifierSchemeDEVAT identifies DE:VAT.
	IdentifierSchemeDEVAT IdentifierScheme = "DE:VAT"
	// IdentifierSchemeDKCVR identifies DK:CVR.
	IdentifierSchemeDKCVR IdentifierScheme = "DK:CVR"
	// IdentifierSchemeDKP identifies DK:P.
	IdentifierSchemeDKP IdentifierScheme = "DK:P"
	// IdentifierSchemeDKSE identifies DK:SE.
	IdentifierSchemeDKSE IdentifierScheme = "DK:SE"
	// IdentifierSchemeEECC identifies EE:CC.
	IdentifierSchemeEECC IdentifierScheme = "EE:CC"
	// IdentifierSchemeEEVAT identifies EE:VAT.
	IdentifierSchemeEEVAT IdentifierScheme = "EE:VAT"
	// IdentifierSchemeESVAT identifies ES:VAT.
	IdentifierSchemeESVAT IdentifierScheme = "ES:VAT"
	// IdentifierSchemeFIOVT2 identifies FI:OVT2.
	IdentifierSchemeFIOVT2 IdentifierScheme = "FI:OVT2"
	// IdentifierSchemeFRCTC identifies FR:CTC.
	IdentifierSchemeFRCTC IdentifierScheme = "FR:CTC"
	// IdentifierSchemeFRSIRENE identifies FR:SIRENE.
	IdentifierSchemeFRSIRENE IdentifierScheme = "FR:SIRENE"
	// IdentifierSchemeFRSIRET identifies FR:SIRET.
	IdentifierSchemeFRSIRET IdentifierScheme = "FR:SIRET"
	// IdentifierSchemeFRVAT identifies FR:VAT.
	IdentifierSchemeFRVAT IdentifierScheme = "FR:VAT"
	// IdentifierSchemeGBVAT identifies GB:VAT.
	IdentifierSchemeGBVAT IdentifierScheme = "GB:VAT"
	// IdentifierSchemeGRVAT identifies GR:VAT.
	IdentifierSchemeGRVAT IdentifierScheme = "GR:VAT"
	// IdentifierSchemeHRVAT identifies HR:VAT.
	IdentifierSchemeHRVAT IdentifierScheme = "HR:VAT"
	// IdentifierSchemeHUVAT identifies HU:VAT.
	IdentifierSchemeHUVAT IdentifierScheme = "HU:VAT"
	// IdentifierSchemeIEVAT identifies IE:VAT.
	IdentifierSchemeIEVAT IdentifierScheme = "IE:VAT"
	// IdentifierSchemeISKT identifies IS:KT.
	IdentifierSchemeISKT IdentifierScheme = "IS:KT"
	// IdentifierSchemeISKTNR identifies IS:KTNR.
	IdentifierSchemeISKTNR IdentifierScheme = "IS:KTNR"
	// IdentifierSchemeITCFI identifies IT:CFI.
	IdentifierSchemeITCFI IdentifierScheme = "IT:CFI"
	// IdentifierSchemeITCOD identifies IT:COD.
	IdentifierSchemeITCOD IdentifierScheme = "IT:COD"
	// IdentifierSchemeITCUUO identifies IT:CUUO.
	IdentifierSchemeITCUUO IdentifierScheme = "IT:CUUO"
	// IdentifierSchemeITFTI identifies IT:FTI.
	IdentifierSchemeITFTI IdentifierScheme = "IT:FTI"
	// IdentifierSchemeITSECETI identifies IT:SECETI.
	IdentifierSchemeITSECETI IdentifierScheme = "IT:SECETI"
	// IdentifierSchemeITSIA identifies IT:SIA.
	IdentifierSchemeITSIA IdentifierScheme = "IT:SIA"
	// IdentifierSchemeITIVA identifies IT:IVA.
	IdentifierSchemeITIVA IdentifierScheme = "IT:IVA"
	// IdentifierSchemeJPIIN identifies JP:IIN.
	IdentifierSchemeJPIIN IdentifierScheme = "JP:IIN"
	// IdentifierSchemeJPSST identifies JP:SST.
	IdentifierSchemeJPSST IdentifierScheme = "JP:SST"
	// IdentifierSchemeLIVAT identifies LI:VAT.
	IdentifierSchemeLIVAT IdentifierScheme = "LI:VAT"
	// IdentifierSchemeLTLEC identifies LT:LEC.
	IdentifierSchemeLTLEC IdentifierScheme = "LT:LEC"
	// IdentifierSchemeLTVAT identifies LT:VAT.
	IdentifierSchemeLTVAT IdentifierScheme = "LT:VAT"
	// IdentifierSchemeLUMAT identifies LU:MAT.
	IdentifierSchemeLUMAT IdentifierScheme = "LU:MAT"
	// IdentifierSchemeLUVAT identifies LU:VAT.
	IdentifierSchemeLUVAT IdentifierScheme = "LU:VAT"
	// IdentifierSchemeLVURN identifies LV:URN.
	IdentifierSchemeLVURN IdentifierScheme = "LV:URN"
	// IdentifierSchemeLVVAT identifies LV:VAT.
	IdentifierSchemeLVVAT IdentifierScheme = "LV:VAT"
	// IdentifierSchemeMCVAT identifies MC:VAT.
	IdentifierSchemeMCVAT IdentifierScheme = "MC:VAT"
	// IdentifierSchemeMEVAT identifies ME:VAT.
	IdentifierSchemeMEVAT IdentifierScheme = "ME:VAT"
	// IdentifierSchemeMKVAT identifies MK:VAT.
	IdentifierSchemeMKVAT IdentifierScheme = "MK:VAT"
	// IdentifierSchemeMTVAT identifies MT:VAT.
	IdentifierSchemeMTVAT IdentifierScheme = "MT:VAT"
	// IdentifierSchemeMYEIF identifies MY:EIF.
	IdentifierSchemeMYEIF IdentifierScheme = "MY:EIF"
	// IdentifierSchemeNGTID identifies NG:TID.
	IdentifierSchemeNGTID IdentifierScheme = "NG:TID"
	// IdentifierSchemeNLKVK identifies NL:KVK.
	IdentifierSchemeNLKVK IdentifierScheme = "NL:KVK"
	// IdentifierSchemeNLOINO identifies NL:OINO.
	IdentifierSchemeNLOINO IdentifierScheme = "NL:OINO"
	// IdentifierSchemeNLVAT identifies NL:VAT.
	IdentifierSchemeNLVAT IdentifierScheme = "NL:VAT"
	// IdentifierSchemeNOORG identifies NO:ORG.
	IdentifierSchemeNOORG IdentifierScheme = "NO:ORG"
	// IdentifierSchemeNOVAT identifies NO:VAT.
	IdentifierSchemeNOVAT IdentifierScheme = "NO:VAT"
	// IdentifierSchemeOMVAT identifies OM:VAT.
	IdentifierSchemeOMVAT IdentifierScheme = "OM:VAT"
	// IdentifierSchemePLVAT identifies PL:VAT.
	IdentifierSchemePLVAT IdentifierScheme = "PL:VAT"
	// IdentifierSchemePTVAT identifies PT:VAT.
	IdentifierSchemePTVAT IdentifierScheme = "PT:VAT"
	// IdentifierSchemeROVAT identifies RO:VAT.
	IdentifierSchemeROVAT IdentifierScheme = "RO:VAT"
	// IdentifierSchemeRSVAT identifies RS:VAT.
	IdentifierSchemeRSVAT IdentifierScheme = "RS:VAT"
	// IdentifierSchemeSEORGNR identifies SE:ORGNR.
	IdentifierSchemeSEORGNR IdentifierScheme = "SE:ORGNR"
	// IdentifierSchemeSGUEN identifies SG:UEN.
	IdentifierSchemeSGUEN IdentifierScheme = "SG:UEN"
	// IdentifierSchemeSIVAT identifies SI:VAT.
	IdentifierSchemeSIVAT IdentifierScheme = "SI:VAT"
	// IdentifierSchemeSKDIC identifies SK:DIC.
	IdentifierSchemeSKDIC IdentifierScheme = "SK:DIC"
	// IdentifierSchemeSKVAT identifies SK:VAT.
	IdentifierSchemeSKVAT IdentifierScheme = "SK:VAT"
	// IdentifierSchemeSMVAT identifies SM:VAT.
	IdentifierSchemeSMVAT IdentifierScheme = "SM:VAT"
	// IdentifierSchemeTRVAT identifies TR:VAT.
	IdentifierSchemeTRVAT IdentifierScheme = "TR:VAT"
	// IdentifierSchemeUSEIN identifies US:EIN.
	IdentifierSchemeUSEIN IdentifierScheme = "US:EIN"
	// IdentifierSchemeVAVAT identifies VA:VAT.
	IdentifierSchemeVAVAT IdentifierScheme = "VA:VAT"
)

// Direction identifies inbound and outbound traffic.
type Direction string

const (
	// DirectionSend identifies Send.
	DirectionSend Direction = "Send"
	// DirectionReceive identifies Receive.
	DirectionReceive Direction = "Receive"
)

// DocumentStatus describes the state of a document.
type DocumentStatus string

const (
	// DocumentStatusPending marks a document awaiting delivery.
	DocumentStatusPending DocumentStatus = "Pending"
	// DocumentStatusReady marks a received document awaiting acknowledgement.
	DocumentStatusReady DocumentStatus = "Ready"
	// DocumentStatusDelivered marks a document delivered to the recipient.
	DocumentStatusDelivered DocumentStatus = "Delivered"
	// DocumentStatusFailed marks a failed delivery.
	DocumentStatusFailed DocumentStatus = "Failed"
)

// DocumentType classifies a business document.
type DocumentType string

const (
	// DocumentTypeApplicationResponse identifies ApplicationResponse.
	DocumentTypeApplicationResponse DocumentType = "ApplicationResponse"
	// DocumentTypeCatalogue identifies Catalogue.
	DocumentTypeCatalogue DocumentType = "Catalogue"
	// DocumentTypeCatalogueDeletion identifies CatalogueDeletion.
	DocumentTypeCatalogueDeletion DocumentType = "CatalogueDeletion"
	// DocumentTypeCatalogueItemSpecificationUpdate identifies CatalogueItemSpecificationUpdate.
	DocumentTypeCatalogueItemSpecificationUpdate DocumentType = "CatalogueItemSpecificationUpdate"
	// DocumentTypeCataloguePricingUpdate identifies CataloguePricingUpdate.
	DocumentTypeCataloguePricingUpdate DocumentType = "CataloguePricingUpdate"
	// DocumentTypeCatalogueRequest identifies CatalogueRequest.
	DocumentTypeCatalogueRequest DocumentType = "CatalogueRequest"
	// DocumentTypeCreditNote identifies CreditNote.
	DocumentTypeCreditNote DocumentType = "CreditNote"
	// DocumentTypeInvoice identifies Invoice.
	DocumentTypeInvoice DocumentType = "Invoice"
	// DocumentTypeOrder identifies Order.
	DocumentTypeOrder DocumentType = "Order"
	// DocumentTypeOrderCancellation identifies OrderCancellation.
	DocumentTypeOrderCancellation DocumentType = "OrderCancellation"
	// DocumentTypeOrderChange identifies OrderChange.
	DocumentTypeOrderChange DocumentType = "OrderChange"
	// DocumentTypeOrderResponse identifies OrderResponse.
	DocumentTypeOrderResponse DocumentType = "OrderResponse"
	// DocumentTypeOrderResponseSimple identifies OrderResponseSimple.
	DocumentTypeOrderResponseSimple DocumentType = "OrderResponseSimple"
	// DocumentTypeReminder identifies Reminder.
	DocumentTypeReminder DocumentType = "Reminder"
	// DocumentTypeStatement identifies Statement.
	DocumentTypeStatement DocumentType = "Statement"
	// DocumentTypeUtilityStatement identifies UtilityStatement.
	DocumentTypeUtilityStatement DocumentType = "UtilityStatement"
	// DocumentTypeOther identifies Other.
	DocumentTypeOther DocumentType = "Other"
)

// DocumentAttemptStatus describes the outcome of a delivery attempt.
type DocumentAttemptStatus string

const (
	// DocumentAttemptStatusPending identifies Pending.
	DocumentAttemptStatusPending DocumentAttemptStatus = "Pending"
	// DocumentAttemptStatusSuccess identifies Success.
	DocumentAttemptStatusSuccess DocumentAttemptStatus = "Success"
	// DocumentAttemptStatusValidationError means the receiving access point rejected validation.
	DocumentAttemptStatusValidationError DocumentAttemptStatus = "ValidationError"
	// DocumentAttemptStatusNetworkError identifies NetworkError.
	DocumentAttemptStatusNetworkError DocumentAttemptStatus = "NetworkError"
	// DocumentAttemptStatusRecipientNotFound means the recipient is unregistered.
	DocumentAttemptStatusRecipientNotFound DocumentAttemptStatus = "RecipientNotFound"
	// DocumentAttemptStatusProfileNotSupported means the recipient does not support the profile.
	DocumentAttemptStatusProfileNotSupported DocumentAttemptStatus = "ProfileNotSupported"
	// DocumentAttemptStatusSenderProfileNotSupported identifies SenderProfileNotSupported.
	DocumentAttemptStatusSenderProfileNotSupported DocumentAttemptStatus = "SenderProfileNotSupported"
	// DocumentAttemptStatusRecipientCertificateInvalid indicates an expired, revoked or untrusted certificate.
	DocumentAttemptStatusRecipientCertificateInvalid DocumentAttemptStatus = "RecipientCertificateInvalid"
	// DocumentAttemptStatusUnknownError identifies UnknownError.
	DocumentAttemptStatusUnknownError DocumentAttemptStatus = "UnknownError"
)

// SubmissionFormat identifies the format of the submitted document.
type SubmissionFormat string

const (
	// SubmissionFormatXML identifies XML.
	SubmissionFormatXML SubmissionFormat = "XML"
	// SubmissionFormatJSON identifies JSON.
	SubmissionFormatJSON SubmissionFormat = "JSON"
)

// InvoiceDocumentType selects the kind of invoice submission.
type InvoiceDocumentType string

const (
	// InvoiceDocumentTypeInvoice identifies Invoice.
	InvoiceDocumentTypeInvoice InvoiceDocumentType = "Invoice"
	// InvoiceDocumentTypeCreditNote identifies CreditNote.
	InvoiceDocumentTypeCreditNote InvoiceDocumentType = "CreditNote"
)

// Locale selects the rendering language.
type Locale string

const (
	// LocaleDA identifies da.
	LocaleDA Locale = "da"
	// LocaleDE identifies de.
	LocaleDE Locale = "de"
	// LocaleEN identifies en.
	LocaleEN Locale = "en"
	// LocaleNB identifies nb.
	LocaleNB Locale = "nb"
	// LocaleSV identifies sv.
	LocaleSV Locale = "sv"
)

// PaymentMeansCode classifies the payment instruction.
type PaymentMeansCode string

const (
	// PaymentMeansCodeCreditTransfer directs a credit transfer to an IBAN.
	PaymentMeansCodeCreditTransfer PaymentMeansCode = "30"
	// PaymentMeansCodeDebitTransfer directs a bank transfer to an IBAN with a BIC.
	PaymentMeansCodeDebitTransfer PaymentMeansCode = "31"
	// PaymentMeansCodePaymentToAccount uses a domestic account number and bank registration code.
	PaymentMeansCodePaymentToAccount PaymentMeansCode = "42"
)

// AccountSchemeID identifies the account numbering scheme.
type AccountSchemeID string

const (
	// AccountSchemeIDIBAN identifies IBAN.
	AccountSchemeIDIBAN AccountSchemeID = "IBAN"
	// AccountSchemeIDDKBBAN identifies DK:BBAN.
	AccountSchemeIDDKBBAN AccountSchemeID = "DK:BBAN"
)

// TaxCategoryCode classifies the line for tax reporting.
type TaxCategoryCode string

const (
	// TaxCategoryCodeS identifies S.
	TaxCategoryCodeS TaxCategoryCode = "S"
	// TaxCategoryCodeAA identifies AA.
	TaxCategoryCodeAA TaxCategoryCode = "AA"
	// TaxCategoryCodeZ identifies Z.
	TaxCategoryCodeZ TaxCategoryCode = "Z"
	// TaxCategoryCodeE identifies E.
	TaxCategoryCodeE TaxCategoryCode = "E"
	// TaxCategoryCodeAE identifies AE.
	TaxCategoryCodeAE TaxCategoryCode = "AE"
	// TaxCategoryCodeK identifies K.
	TaxCategoryCodeK TaxCategoryCode = "K"
	// TaxCategoryCodeG identifies G.
	TaxCategoryCodeG TaxCategoryCode = "G"
	// TaxCategoryCodeO identifies O.
	TaxCategoryCodeO TaxCategoryCode = "O"
	// TaxCategoryCodeL identifies L.
	TaxCategoryCodeL TaxCategoryCode = "L"
	// TaxCategoryCodeM identifies M.
	TaxCategoryCodeM TaxCategoryCode = "M"
)

// Currency is the currency code for invoice amounts.
type Currency string

const (
	// CurrencyAED identifies AED.
	CurrencyAED Currency = "AED"
	// CurrencyAFN identifies AFN.
	CurrencyAFN Currency = "AFN"
	// CurrencyALL identifies ALL.
	CurrencyALL Currency = "ALL"
	// CurrencyAMD identifies AMD.
	CurrencyAMD Currency = "AMD"
	// CurrencyAOA identifies AOA.
	CurrencyAOA Currency = "AOA"
	// CurrencyARS identifies ARS.
	CurrencyARS Currency = "ARS"
	// CurrencyAUD identifies AUD.
	CurrencyAUD Currency = "AUD"
	// CurrencyAWG identifies AWG.
	CurrencyAWG Currency = "AWG"
	// CurrencyAZN identifies AZN.
	CurrencyAZN Currency = "AZN"
	// CurrencyBAM identifies BAM.
	CurrencyBAM Currency = "BAM"
	// CurrencyBBD identifies BBD.
	CurrencyBBD Currency = "BBD"
	// CurrencyBDT identifies BDT.
	CurrencyBDT Currency = "BDT"
	// CurrencyBHD identifies BHD.
	CurrencyBHD Currency = "BHD"
	// CurrencyBIF identifies BIF.
	CurrencyBIF Currency = "BIF"
	// CurrencyBMD identifies BMD.
	CurrencyBMD Currency = "BMD"
	// CurrencyBND identifies BND.
	CurrencyBND Currency = "BND"
	// CurrencyBOB identifies BOB.
	CurrencyBOB Currency = "BOB"
	// CurrencyBRL identifies BRL.
	CurrencyBRL Currency = "BRL"
	// CurrencyBSD identifies BSD.
	CurrencyBSD Currency = "BSD"
	// CurrencyBTN identifies BTN.
	CurrencyBTN Currency = "BTN"
	// CurrencyBWP identifies BWP.
	CurrencyBWP Currency = "BWP"
	// CurrencyBYN identifies BYN.
	CurrencyBYN Currency = "BYN"
	// CurrencyBZD identifies BZD.
	CurrencyBZD Currency = "BZD"
	// CurrencyCAD identifies CAD.
	CurrencyCAD Currency = "CAD"
	// CurrencyCDF identifies CDF.
	CurrencyCDF Currency = "CDF"
	// CurrencyCHF identifies CHF.
	CurrencyCHF Currency = "CHF"
	// CurrencyCLP identifies CLP.
	CurrencyCLP Currency = "CLP"
	// CurrencyCNY identifies CNY.
	CurrencyCNY Currency = "CNY"
	// CurrencyCOP identifies COP.
	CurrencyCOP Currency = "COP"
	// CurrencyCRC identifies CRC.
	CurrencyCRC Currency = "CRC"
	// CurrencyCUP identifies CUP.
	CurrencyCUP Currency = "CUP"
	// CurrencyCVE identifies CVE.
	CurrencyCVE Currency = "CVE"
	// CurrencyCZK identifies CZK.
	CurrencyCZK Currency = "CZK"
	// CurrencyDJF identifies DJF.
	CurrencyDJF Currency = "DJF"
	// CurrencyDKK identifies DKK.
	CurrencyDKK Currency = "DKK"
	// CurrencyDOP identifies DOP.
	CurrencyDOP Currency = "DOP"
	// CurrencyDZD identifies DZD.
	CurrencyDZD Currency = "DZD"
	// CurrencyEGP identifies EGP.
	CurrencyEGP Currency = "EGP"
	// CurrencyERN identifies ERN.
	CurrencyERN Currency = "ERN"
	// CurrencyETB identifies ETB.
	CurrencyETB Currency = "ETB"
	// CurrencyEUR identifies EUR.
	CurrencyEUR Currency = "EUR"
	// CurrencyFJD identifies FJD.
	CurrencyFJD Currency = "FJD"
	// CurrencyFKP identifies FKP.
	CurrencyFKP Currency = "FKP"
	// CurrencyGBP identifies GBP.
	CurrencyGBP Currency = "GBP"
	// CurrencyGEL identifies GEL.
	CurrencyGEL Currency = "GEL"
	// CurrencyGHS identifies GHS.
	CurrencyGHS Currency = "GHS"
	// CurrencyGIP identifies GIP.
	CurrencyGIP Currency = "GIP"
	// CurrencyGMD identifies GMD.
	CurrencyGMD Currency = "GMD"
	// CurrencyGNF identifies GNF.
	CurrencyGNF Currency = "GNF"
	// CurrencyGTQ identifies GTQ.
	CurrencyGTQ Currency = "GTQ"
	// CurrencyGYD identifies GYD.
	CurrencyGYD Currency = "GYD"
	// CurrencyHKD identifies HKD.
	CurrencyHKD Currency = "HKD"
	// CurrencyHNL identifies HNL.
	CurrencyHNL Currency = "HNL"
	// CurrencyHTG identifies HTG.
	CurrencyHTG Currency = "HTG"
	// CurrencyHUF identifies HUF.
	CurrencyHUF Currency = "HUF"
	// CurrencyIDR identifies IDR.
	CurrencyIDR Currency = "IDR"
	// CurrencyILS identifies ILS.
	CurrencyILS Currency = "ILS"
	// CurrencyINR identifies INR.
	CurrencyINR Currency = "INR"
	// CurrencyIQD identifies IQD.
	CurrencyIQD Currency = "IQD"
	// CurrencyIRR identifies IRR.
	CurrencyIRR Currency = "IRR"
	// CurrencyISK identifies ISK.
	CurrencyISK Currency = "ISK"
	// CurrencyJMD identifies JMD.
	CurrencyJMD Currency = "JMD"
	// CurrencyJOD identifies JOD.
	CurrencyJOD Currency = "JOD"
	// CurrencyJPY identifies JPY.
	CurrencyJPY Currency = "JPY"
	// CurrencyKES identifies KES.
	CurrencyKES Currency = "KES"
	// CurrencyKGS identifies KGS.
	CurrencyKGS Currency = "KGS"
	// CurrencyKHR identifies KHR.
	CurrencyKHR Currency = "KHR"
	// CurrencyKMF identifies KMF.
	CurrencyKMF Currency = "KMF"
	// CurrencyKPW identifies KPW.
	CurrencyKPW Currency = "KPW"
	// CurrencyKRW identifies KRW.
	CurrencyKRW Currency = "KRW"
	// CurrencyKWD identifies KWD.
	CurrencyKWD Currency = "KWD"
	// CurrencyKYD identifies KYD.
	CurrencyKYD Currency = "KYD"
	// CurrencyKZT identifies KZT.
	CurrencyKZT Currency = "KZT"
	// CurrencyLAK identifies LAK.
	CurrencyLAK Currency = "LAK"
	// CurrencyLBP identifies LBP.
	CurrencyLBP Currency = "LBP"
	// CurrencyLKR identifies LKR.
	CurrencyLKR Currency = "LKR"
	// CurrencyLRD identifies LRD.
	CurrencyLRD Currency = "LRD"
	// CurrencyLSL identifies LSL.
	CurrencyLSL Currency = "LSL"
	// CurrencyLYD identifies LYD.
	CurrencyLYD Currency = "LYD"
	// CurrencyMAD identifies MAD.
	CurrencyMAD Currency = "MAD"
	// CurrencyMDL identifies MDL.
	CurrencyMDL Currency = "MDL"
	// CurrencyMGA identifies MGA.
	CurrencyMGA Currency = "MGA"
	// CurrencyMKD identifies MKD.
	CurrencyMKD Currency = "MKD"
	// CurrencyMMK identifies MMK.
	CurrencyMMK Currency = "MMK"
	// CurrencyMNT identifies MNT.
	CurrencyMNT Currency = "MNT"
	// CurrencyMOP identifies MOP.
	CurrencyMOP Currency = "MOP"
	// CurrencyMRU identifies MRU.
	CurrencyMRU Currency = "MRU"
	// CurrencyMUR identifies MUR.
	CurrencyMUR Currency = "MUR"
	// CurrencyMVR identifies MVR.
	CurrencyMVR Currency = "MVR"
	// CurrencyMWK identifies MWK.
	CurrencyMWK Currency = "MWK"
	// CurrencyMXN identifies MXN.
	CurrencyMXN Currency = "MXN"
	// CurrencyMYR identifies MYR.
	CurrencyMYR Currency = "MYR"
	// CurrencyMZN identifies MZN.
	CurrencyMZN Currency = "MZN"
	// CurrencyNAD identifies NAD.
	CurrencyNAD Currency = "NAD"
	// CurrencyNGN identifies NGN.
	CurrencyNGN Currency = "NGN"
	// CurrencyNIO identifies NIO.
	CurrencyNIO Currency = "NIO"
	// CurrencyNOK identifies NOK.
	CurrencyNOK Currency = "NOK"
	// CurrencyNPR identifies NPR.
	CurrencyNPR Currency = "NPR"
	// CurrencyNZD identifies NZD.
	CurrencyNZD Currency = "NZD"
	// CurrencyOMR identifies OMR.
	CurrencyOMR Currency = "OMR"
	// CurrencyPAB identifies PAB.
	CurrencyPAB Currency = "PAB"
	// CurrencyPEN identifies PEN.
	CurrencyPEN Currency = "PEN"
	// CurrencyPGK identifies PGK.
	CurrencyPGK Currency = "PGK"
	// CurrencyPHP identifies PHP.
	CurrencyPHP Currency = "PHP"
	// CurrencyPKR identifies PKR.
	CurrencyPKR Currency = "PKR"
	// CurrencyPLN identifies PLN.
	CurrencyPLN Currency = "PLN"
	// CurrencyPYG identifies PYG.
	CurrencyPYG Currency = "PYG"
	// CurrencyQAR identifies QAR.
	CurrencyQAR Currency = "QAR"
	// CurrencyRON identifies RON.
	CurrencyRON Currency = "RON"
	// CurrencyRSD identifies RSD.
	CurrencyRSD Currency = "RSD"
	// CurrencyRUB identifies RUB.
	CurrencyRUB Currency = "RUB"
	// CurrencyRWF identifies RWF.
	CurrencyRWF Currency = "RWF"
	// CurrencySAR identifies SAR.
	CurrencySAR Currency = "SAR"
	// CurrencySBD identifies SBD.
	CurrencySBD Currency = "SBD"
	// CurrencySCR identifies SCR.
	CurrencySCR Currency = "SCR"
	// CurrencySDG identifies SDG.
	CurrencySDG Currency = "SDG"
	// CurrencySEK identifies SEK.
	CurrencySEK Currency = "SEK"
	// CurrencySGD identifies SGD.
	CurrencySGD Currency = "SGD"
	// CurrencySHP identifies SHP.
	CurrencySHP Currency = "SHP"
	// CurrencySLE identifies SLE.
	CurrencySLE Currency = "SLE"
	// CurrencySOS identifies SOS.
	CurrencySOS Currency = "SOS"
	// CurrencySRD identifies SRD.
	CurrencySRD Currency = "SRD"
	// CurrencySSP identifies SSP.
	CurrencySSP Currency = "SSP"
	// CurrencySTN identifies STN.
	CurrencySTN Currency = "STN"
	// CurrencySVC identifies SVC.
	CurrencySVC Currency = "SVC"
	// CurrencySYP identifies SYP.
	CurrencySYP Currency = "SYP"
	// CurrencySZL identifies SZL.
	CurrencySZL Currency = "SZL"
	// CurrencyTHB identifies THB.
	CurrencyTHB Currency = "THB"
	// CurrencyTJS identifies TJS.
	CurrencyTJS Currency = "TJS"
	// CurrencyTMT identifies TMT.
	CurrencyTMT Currency = "TMT"
	// CurrencyTND identifies TND.
	CurrencyTND Currency = "TND"
	// CurrencyTOP identifies TOP.
	CurrencyTOP Currency = "TOP"
	// CurrencyTRY identifies TRY.
	CurrencyTRY Currency = "TRY"
	// CurrencyTTD identifies TTD.
	CurrencyTTD Currency = "TTD"
	// CurrencyTWD identifies TWD.
	CurrencyTWD Currency = "TWD"
	// CurrencyTZS identifies TZS.
	CurrencyTZS Currency = "TZS"
	// CurrencyUAH identifies UAH.
	CurrencyUAH Currency = "UAH"
	// CurrencyUGX identifies UGX.
	CurrencyUGX Currency = "UGX"
	// CurrencyUSD identifies USD.
	CurrencyUSD Currency = "USD"
	// CurrencyUYU identifies UYU.
	CurrencyUYU Currency = "UYU"
	// CurrencyUZS identifies UZS.
	CurrencyUZS Currency = "UZS"
	// CurrencyVED identifies VED.
	CurrencyVED Currency = "VED"
	// CurrencyVES identifies VES.
	CurrencyVES Currency = "VES"
	// CurrencyVND identifies VND.
	CurrencyVND Currency = "VND"
	// CurrencyVUV identifies VUV.
	CurrencyVUV Currency = "VUV"
	// CurrencyWST identifies WST.
	CurrencyWST Currency = "WST"
	// CurrencyXAF identifies XAF.
	CurrencyXAF Currency = "XAF"
	// CurrencyXCD identifies XCD.
	CurrencyXCD Currency = "XCD"
	// CurrencyXCG identifies XCG.
	CurrencyXCG Currency = "XCG"
	// CurrencyXOF identifies XOF.
	CurrencyXOF Currency = "XOF"
	// CurrencyXPF identifies XPF.
	CurrencyXPF Currency = "XPF"
	// CurrencyYER identifies YER.
	CurrencyYER Currency = "YER"
	// CurrencyZAR identifies ZAR.
	CurrencyZAR Currency = "ZAR"
	// CurrencyZMW identifies ZMW.
	CurrencyZMW Currency = "ZMW"
	// CurrencyZWG identifies ZWG.
	CurrencyZWG Currency = "ZWG"
)
