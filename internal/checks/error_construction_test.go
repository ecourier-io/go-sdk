package ecourier_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	sdk "github.com/ecourier-io/go-sdk"
)

func TestErrorConstruction(t *testing.T) {
	response := &http.Response{StatusCode: 400}
	code := "invalid"
	base := sdk.Error{Message: "Rejected", Status: 400, Response: response, ErrorCode: &code}
	for _, err := range []error{
		&base,
		&sdk.BadRequestError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.AuthenticationError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.PaymentRequiredError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.ForbiddenError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.NotFoundError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.GoneError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.FailedDependencyError{Message: base.Message, Status: 400, Response: response, ErrorCode: &code},
		&sdk.ValidationError{Message: base.Message, Status: 400, Response: response,
			ErrorCode: &code, Errors: map[string][]string{"name": {"empty"}}},
		&sdk.RateLimitExceededError{Message: base.Message, Status: 400, Response: response,
			ErrorCode: &code, RetryAfter: new(2)},
	} {
		t.Run(fmt.Sprintf("%T", err), func(t *testing.T) {
			value := checkedError[*sdk.Error](t, err)
			if *value != base || err.Error() != "ecourier: Rejected" {
				t.Fatal(value)
			}
		})
	}
}

func TestResponseErrorConstruction(t *testing.T) {
	response := &http.Response{StatusCode: 200}
	if !errors.Is(sdk.ErrInvalidArgument, sdk.ErrInvalidArgument) {
		t.Fatal("argument sentinel")
	}
	network := sdk.NetworkError{Message: "timeout"}
	if network.Error() != "ecourier: timeout" {
		t.Fatal(network)
	}
	for _, err := range []error{&sdk.UnexpectedResponseError{Response: response},
		&sdk.MissingResponseFieldError{DataClass: "Page", Field: "data", Response: response},
		&sdk.InvalidResponseFieldError{DataClass: "Page", Field: "data", Response: response}} {
		if checkedError[*sdk.UnexpectedResponseError](t, err).Response != response {
			t.Fatal(err)
		}
	}
}

func TestRateErrorConstruction(t *testing.T) {
	stamp := time.Unix(42, 0)
	rate := sdk.RateLimitExceededError{Limit: new(2), Remaining: new(0), RetryAfter: new(4), ResetsAt: &stamp}
	if *rate.Limit != 2 || *rate.Remaining != 0 || *rate.RetryAfter != 4 || !rate.ResetsAt.Equal(stamp) {
		t.Fatal(rate)
	}
}

func TestErrorLiteralCauses(t *testing.T) {
	cause := errors.New("private diagnostic")
	field := &sdk.InvalidResponseFieldError{DataClass: "CompanyData", Field: "name", Err: cause}
	for _, err := range []error{
		&sdk.NetworkError{Message: "timeout", Err: cause},
		&sdk.UnexpectedResponseError{Message: "cannot decode", Err: cause},
		field,
	} {
		if !errors.Is(err, cause) {
			t.Errorf("%T lost its cause", err)
		}
	}
	parent := checkedError[*sdk.UnexpectedResponseError](t, field)
	if parent.Err != cause || field.Error() != "ecourier: invalid CompanyData.name" {
		t.Fatal("field error lost its diagnostic or cause")
	}
}
