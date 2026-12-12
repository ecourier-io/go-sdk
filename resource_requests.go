package ecourier

import (
	"context"
	"strings"
)

func resourcePath(prefix, id, name, suffix string) (string, error) {
	part, err := segment(id, name)
	return prefix + "/" + part + suffix, err
}

func resourceRequest(ctx context.Context, t *transport, method, path string,
	body any, arg string) (*exchangeResponse, error) {
	var options requestOptions
	if body != nil {
		value, err := modelJSON(body, arg)
		if err != nil {
			return nil, err
		}
		options.body = value
		options.contentType = "application/json"
	}
	return t.send(ctx, method, path, options, false)
}

func resourceChange(ctx context.Context, t *transport, method, prefix, id string, body any) (*exchangeResponse, error) {
	name := "company"
	if strings.HasPrefix(prefix, "/participants") {
		name = "participant"
	}
	path, err := resourcePath(prefix, id, name, "")
	if err != nil {
		return nil, err
	}
	return resourceRequest(ctx, t, method, path, body, "data")
}
