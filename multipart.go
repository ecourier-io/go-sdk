package ecourier

import (
	"bytes"
	"mime/multipart"
)

// Build form fields from the same validated signer values used for JSON registration.
func agreementForm(data SubmitAuthorisationPDFData) (requestOptions, error) {
	if _, err := modelJSON(data.Signer, "data.Signer"); err != nil {
		return requestOptions{}, err
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	file, err := writer.CreateFormFile("pdf", "authorisation.pdf")
	if err != nil {
		return requestOptions{}, err
	}
	if _, err = file.Write(data.PDF); err != nil {
		return requestOptions{}, err
	}
	fields := map[string]string{"first_name": data.Signer.FirstName,
		"last_name": data.Signer.LastName, "title": data.Signer.Title}
	for name, value := range fields {
		if err = writer.WriteField("signer["+name+"]", value); err != nil {
			return requestOptions{}, err
		}
	}
	if err = writer.Close(); err != nil {
		return requestOptions{}, err
	}
	return requestOptions{body: buf.Bytes(), contentType: writer.FormDataContentType()}, nil
}
