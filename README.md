# eCourier Go SDK

Send invoices and credit notes, receive documents, and look up what a trading partner can receive on Peppol or NemHandel. The SDK uses Go 1.26 or later and the standard HTTP client. [eCourier API reference](https://docs.ecourier.io/api-reference/v1)

```sh
go get github.com/ecourier-io/go-sdk
```

### Create a client

Create one client per API key and share it across goroutines. The key selects test or live mode. `NewClient` rejects keys with leading or trailing spaces or tabs. Each stream has one reader at a time. Close the response body from raw methods and the stream from each download. The examples below use these imports.

```go
package integration

import (
    "context"
    "errors"
    "fmt"
    "io"
    "net/http"
    "os"
    "time"

    "github.com/ecourier-io/go-sdk"
)
```

```go
func clientFromEnvironment() (*ecourier.Client, error) {
    return ecourier.NewClient(os.Getenv("ECOURIER_API_KEY"), nil)
}
```

The default endpoint is `https://api.ecourier.io/v1`. Set `ClientOptions.BaseURL` to replace the entire URL. Plain HTTP is supported for loopback testing. The connection timeout defaults to 10 seconds and the request timeout to 100 seconds. Both accept pointers to positive `time.Duration` values.

```go
func clientWithTimeouts(key string) (*ecourier.Client, error) {
    return ecourier.NewClient(key, &ecourier.ClientOptions{
        ConnectTimeout: new(5 * time.Second),
        RequestTimeout: new(30 * time.Second),
    })
}
```

### Companies

Lists make their first request when you iterate or fetch a page. An early return from the loop leaves subsequent pages unfetched. `Page` fetches one page with its totals. Iteration uses the context passed to `List`. Pass a context to `Page` for its single request.

```go
func companyNames(ctx context.Context, client *ecourier.Client, out io.Writer) error {
    companies := client.Companies.List(ctx, &ecourier.CompaniesListOptions{Country: []string{"DK"}})
    for company, err := range companies.Items() {
        if err != nil { return err }
        if _, err := fmt.Fprintln(out, company.Name); err != nil { return err }
    }
    return nil
}

func companyPage(ctx context.Context, client *ecourier.Client, number int) (ecourier.Page[ecourier.CompanyListItemData], error) {
    return client.Companies.List(ctx, nil).Page(ctx, number)
}

func companyDetails(ctx context.Context, client *ecourier.Client, id string) (ecourier.CompanyData, error) {
    return client.Companies.Find(ctx, id)
}

func companyResponse(ctx context.Context, client *ecourier.Client, id string) (*http.Response, error) {
    return client.Companies.Get(ctx, id)
}
```

For the standard signing flow, supply the person who will sign the agreement. A team using the custom signing flow can upload its signed PDF. Keep a returned sign URL private.

```go
func registerCompany(ctx context.Context, client *ecourier.Client, name, number string,
    signer ecourier.CompanyAuthorisationSignerData) (ecourier.CompanyData, error) {
    return client.Companies.Create(ctx, ecourier.CreateCompanyData{
        Name: name, Country: "DK", CompanyNo: number,
        Signer: ecourier.Value(signer),
    })
}

func renameCompany(ctx context.Context, client *ecourier.Client, id, name string) (ecourier.CompanyData, error) {
    return client.Companies.Update(ctx, id, ecourier.UpdateCompanyData{Name: name})
}

func uploadAgreement(ctx context.Context, client *ecourier.Client, id string, pdf []byte,
    signer ecourier.CompanyAuthorisationSignerData) (ecourier.CompanyData, error) {
    return client.Companies.SubmitAuthorisationPDF(ctx, id, ecourier.SubmitAuthorisationPDFData{
        PDF: pdf, Signer: signer,
    })
}

func deleteCompany(ctx context.Context, client *ecourier.Client, id string) error {
    return client.Companies.Delete(ctx, id)
}
```

### Participants and lookup

A participant registers an identifier for a company on one or more channels. For optional request fields, a nil pointer omits the field. For nullable fields, the zero value of `NullOr[T]` omits it, `ecourier.Null[T]()` sends JSON null, and `ecourier.Value(value)` sends the value, including zero or an empty string.

```go
func registerParticipant(ctx context.Context, client *ecourier.Client, companyID, number string) (ecourier.ParticipantData, error) {
    return client.Participants.Create(ctx, ecourier.CreateParticipantData{
        CompanyID: companyID, Scheme: ecourier.IdentifierSchemeDKCVR,
        Identifier: ecourier.Value(number), Channels: []ecourier.Channel{ecourier.ChannelPeppol},
    })
}

func registrations(ctx context.Context, client *ecourier.Client, companyID string) (ecourier.Page[ecourier.ParticipantData], error) {
    options := &ecourier.ParticipantsListOptions{CompanyID: []string{companyID}}
    return client.Participants.List(ctx, options).Page(ctx, 1)
}

func participant(ctx context.Context, client *ecourier.Client, id string) (ecourier.ParticipantData, error) {
    return client.Participants.Find(ctx, id)
}

func participantResponse(ctx context.Context, client *ecourier.Client, id string) (*http.Response, error) {
    return client.Participants.Get(ctx, id)
}

func restoreDefaultCapabilities(ctx context.Context, client *ecourier.Client, id string) (ecourier.ParticipantData, error) {
    return client.Participants.Update(ctx, id, ecourier.UpdateParticipantData{CapabilitySetID: ecourier.Null[string]()})
}

func removeRegistration(ctx context.Context, client *ecourier.Client, id string) error {
    return client.Participants.Delete(ctx, id)
}
```

Use the lookup resource to see which document types and profiles a recipient has registered. A recipient can have registered capabilities even if its business card has no name.

```go
func recipientCapabilities(ctx context.Context, client *ecourier.Client, number string) (ecourier.ParticipantLookupData, error) {
    return client.Lookup.FindParticipant(ctx, ecourier.ChannelPeppol, ecourier.IdentifierSchemeDKCVR, number)
}

func registryResponse(ctx context.Context, client *ecourier.Client, number string) (*http.Response, error) {
    return client.Lookup.Get(ctx, ecourier.ChannelPeppol, ecourier.IdentifierSchemeDKCVR, number)
}
```

### Documents

Filter the list by `Type`, `UblID` or `UblUUID`. Each accepts multiple values.
Spaces, commas and leading zeroes are part of an identifier. Each list item exposes
`Ubl.ID` and `Ubl.UUID` when available. The creation window includes `CreatedFrom`
and excludes `CreatedTo`. Use `time.Time` values for both bounds.
The SDK converts the bounds to UTC. The API accepts up to six fractional digits.

Pass a pointer to `DocumentsSendJSONOptions` or `DocumentsSendXMLOptions` as the last argument, or `nil` to omit both headers.
For JSON and XML sends, set `IdempotencyKey` to identify one submission.
If the outcome is uncertain, repeat the same request with the same key in the same team
and mode before expiry to get the original document ID. A different request with that
key returns HTTP 422 (`Api.IdempotencyConflict`). Quote keys containing commas.
The SDK rejects leading or trailing spaces and tabs. Spaces inside quotes are preserved.
The default lifetime is 24 hours. Set `IdempotencyKeyTtl` in seconds (86400 to 2592000).
The SDK does not retry automatically. A send without a key or after expiry can create a duplicate.

Send a structured invoice or credit note with decimal amounts and quantities written as strings. Give dates as `YYYY-MM-DD`. The API validates the document. For XML submissions the SDK sends the supplied bytes unchanged.

```go
func submitInvoice(ctx context.Context, client *ecourier.Client, invoice ecourier.InvoiceDocumentData) (ecourier.SendDocumentData, error) {
    return client.Documents.SendJSON(ctx, ecourier.ChannelPeppol, invoice, nil)
}

func submitXML(ctx context.Context, client *ecourier.Client, xml []byte, sender, recipient string) (ecourier.SendDocumentData, error) {
    return client.Documents.SendXML(ctx, xml, ecourier.ChannelPeppol,
        ecourier.IdentifierSchemeDKCVR, sender, ecourier.IdentifierSchemeGLN, recipient, nil)
}

func incoming(ctx context.Context, client *ecourier.Client) (ecourier.Page[ecourier.DocumentListItemData], error) {
    return client.Documents.List(ctx, &ecourier.DocumentsListOptions{
        Direction: []ecourier.Direction{ecourier.DirectionReceive},
    }).Page(ctx, 1)
}

func track(ctx context.Context, client *ecourier.Client, id string) (ecourier.DocumentData, error) {
    return client.Documents.Find(ctx, id)
}

func documentResponse(ctx context.Context, client *ecourier.Client, id string) (*http.Response, error) {
    return client.Documents.Get(ctx, id)
}

func saveXML(ctx context.Context, client *ecourier.Client, id string, dst io.Writer) error {
    body, err := client.Documents.ContentAsXML(ctx, id)
    if err != nil { return err }
    defer body.Close()
    _, err = io.Copy(dst, body)
    return err
}

func htmlStream(ctx context.Context, client *ecourier.Client, id string) (io.ReadCloser, error) {
    return client.Documents.RenderAsHTML(ctx, id, &ecourier.DocumentsRenderAsHTMLOptions{Locale: new(ecourier.LocaleEN)})
}

func pdfStream(ctx context.Context, client *ecourier.Client, id string) (io.ReadCloser, error) {
    return client.Documents.RenderAsPDF(ctx, id, nil)
}

func acknowledge(ctx context.Context, client *ecourier.Client, id string) (ecourier.DocumentData, error) {
    return client.Documents.MarkDelivered(ctx, id, nil)
}
```

Enum values are string types. A new status such as `"Processing"` reaches you as `ecourier.DocumentStatus("Processing")`. A `switch` can handle unfamiliar values in its default branch.

### Other endpoints

Use `Request` for operations beyond the named resources. Set `RequestOptions.Query` for repeated values, `Headers` for additional headers, and either `JSON` for an encoded JSON value or `Body` for raw bytes. The SDK adds its credentials and handles error statuses.

```go
func customRequest(ctx context.Context, client *ecourier.Client, path string) (*http.Response, error) {
    return client.Request(ctx, http.MethodGet, path, nil)
}
```

### Errors

Use `errors.As` to inspect API errors. Each exposes `Status`, `Message`, an optional `ErrorCode`, and the HTTP `Response`. Read the original bytes once from `Response.Body`. Server diagnostics and bodies can contain customer data.

| HTTP status | Go error |
| --- | --- |
| 400 | `*BadRequestError` |
| 401 | `*AuthenticationError` |
| 402 | `*PaymentRequiredError` |
| 403 | `*ForbiddenError` |
| 404 | `*NotFoundError` |
| 410 | `*GoneError` |
| 422 | `*ValidationError` |
| 424 | `*FailedDependencyError` |
| 429 | `*RateLimitExceededError` |
| Other unsuccessful statuses, including redirects | `*Error` |

```go
func fieldMessages(err error) map[string][]string {
    var validation *ecourier.ValidationError
    if errors.As(err, &validation) { return validation.Errors }
    return nil
}

func retryDelay(err error) (int, bool) {
    var limited *ecourier.RateLimitExceededError
    if errors.As(err, &limited) && limited.RetryAfter != nil { return *limited.RetryAfter, true }
    return 0, false
}
```

`RetryAfter` is in seconds. `Limit`, `Remaining` and `ResetsAt` expose the other rate-limit headers when available. `*NetworkError` unwraps to the connection or timeout error. `*UnexpectedResponseError` matches unreadable responses, including `*MissingResponseFieldError` and `*InvalidResponseFieldError`. Test an invalid argument with `errors.Is(err, ecourier.ErrInvalidArgument)`.

To test error handling, construct a pointer with named fields. Set `Status`, `Message` and any rate-limit fields you need directly. The SDK reads these from the response when it makes a request. To simulate a timeout, use `&ecourier.NetworkError{Message: "timeout", Err: context.DeadlineExceeded}`. The `Err` field on `NetworkError`, `UnexpectedResponseError` and `InvalidResponseFieldError` preserves the cause for `errors.Is` and `errors.As`.

### Webhooks

Verify the signature over the exact request bytes before parsing. Deduplicate deliveries by `EventID` because eCourier retries them. Persist the event or enqueue the work durably, then respond with 2xx quickly. Handle processing outside the HTTP handler. An older delivery can have empty document fields.

```go
func verifiedEvent(r *http.Request, body []byte, secret string) (ecourier.WebhookEvent, error) {
    if !ecourier.VerifyWebhookSignature(body, r.Header.Get("Signature"), secret) {
        return nil, errors.New("invalid eCourier signature")
    }
    return ecourier.ParseWebhookEvent(body)
}
```

Use a type switch on the event. A `*DocumentWebhook` has the document snapshot at the time of the event. A `*UnknownWebhook` preserves the original event name and the raw JSON payload.

Released under the MIT license. [License](LICENSE)
