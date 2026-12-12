package ecourier

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func textMember(raw json.RawMessage, key string) *string {
	var value *string
	if json.Unmarshal(raw, &value) != nil || value == nil {
		return nil
	}
	safe := strings.ReplaceAll(*value, key, "[redacted]")
	return &safe
}

func fieldErrors(raw json.RawMessage, key string) map[string][]string {
	result := map[string][]string{}
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil {
		return result
	}
	for name, field := range object {
		var list []*string
		if json.Unmarshal(field, &list) != nil || list == nil {
			continue
		}
		if messages, ok := safeMessages(list, key); ok {
			result[strings.ReplaceAll(name, key, "[redacted]")] = messages
		}
	}
	return result
}

func safeMessages(list []*string, key string) ([]string, bool) {
	out := make([]string, 0, len(list))
	for _, item := range list {
		if item == nil {
			return nil, false
		}
		out = append(out, strings.ReplaceAll(*item, key, "[redacted]"))
	}
	return out, true
}

func headerNumber(resp *http.Response, name string) *int {
	value := resp.Header.Get(name)
	if strings.Trim(value, "0123456789") != "" {
		return nil
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}
	return &number
}

func rateError(base *Error) *RateLimitExceededError {
	r := base.Response
	e := &RateLimitExceededError{Message: base.Message, Status: base.Status,
		ErrorCode: base.ErrorCode, Response: r,
		RetryAfter: headerNumber(r, "Retry-After"), Limit: headerNumber(r, "X-RateLimit-Limit"),
		Remaining: headerNumber(r, "X-RateLimit-Remaining")}
	e.ResetsAt = resetTime(r.Header.Get("X-RateLimit-Reset"))
	return e
}

func statusError(resp *http.Response, body []byte, key string) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		fields = nil
	}
	message := fmt.Sprintf("Request failed with status %d.", resp.StatusCode)
	if m := textMember(fields["message"], key); m != nil {
		message = *m
	}
	base := &Error{Message: message, Status: resp.StatusCode,
		ErrorCode: textMember(fields["code"], key), Response: resp}
	switch resp.StatusCode {
	case 422:
		return &ValidationError{Message: message, Status: 422,
			ErrorCode: base.ErrorCode,
			Response:  resp, Errors: fieldErrors(fields["errors"], key)}
	case 429:
		return rateError(base)
	default:
		return simpleStatus(base)
	}
}

func simpleStatus(base *Error) error {
	switch base.Status {
	case 400:
		return (*BadRequestError)(base)
	case 401:
		return (*AuthenticationError)(base)
	case 402:
		return (*PaymentRequiredError)(base)
	case 403:
		return (*ForbiddenError)(base)
	case 404:
		return (*NotFoundError)(base)
	case 410:
		return (*GoneError)(base)
	case 424:
		return (*FailedDependencyError)(base)
	default:
		return base
	}
}

func resetTime(value string) *time.Time {
	if strings.Trim(value, "0123456789") != "" {
		return nil
	}
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	instant := time.Unix(seconds, 0).UTC()
	// time.Unix accepts some seconds beyond the last instant time.Time can order correctly.
	if instant.Before(time.Unix(0, 0)) {
		return nil
	}
	return &instant
}
