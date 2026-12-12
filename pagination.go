package ecourier

import (
	"context"
	"encoding/json"
	"iter"
	"net/url"
	"reflect"
	"strconv"
)

// Page holds the items and pagination metadata for a single page.
type Page[T any] struct {
	// Items contains the items in server order.
	Items []T
	// CurrentPage is the number of the returned page.
	CurrentPage int
	// LastPage is the final page number.
	LastPage int
	// PerPage is the requested page size.
	PerPage int
	// Total counts matching items across all pages.
	Total int
}

// Paginator fetches pages on demand and uses the List context when iterating over Items.
type Paginator[T any] struct {
	ctx   context.Context
	fetch func(context.Context, int, bool) (Page[T], error)
}

// Items yields every matching item in server order and stops at the first error.
func (p *Paginator[T]) Items() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for number := 1; ; number++ {
			page, err := p.fetch(p.ctx, number, false)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range page.Items {
				if !yield(item, nil) {
					return
				}
			}
			if number >= page.LastPage {
				return
			}
		}
	}
}

// Page fetches page number with its totals in one request using ctx.
func (p *Paginator[T]) Page(ctx context.Context, number int) (Page[T], error) {
	return p.fetch(ctx, number, true)
}

func list[T any](ctx context.Context, t *transport, path string, params url.Values) *Paginator[T] {
	return &Paginator[T]{ctx: ctx, fetch: func(ctx context.Context, n int, full bool) (Page[T], error) {
		q := url.Values{}
		for k, v := range params {
			q[k] = v
		}
		q.Set("page", strconv.Itoa(n))
		r, err := t.send(ctx, "GET", path, requestOptions{query: q}, false)
		if err != nil {
			return Page[T]{}, err
		}
		return readPage[T](r, full)
	}}
}

func readPage[T any](reply *exchangeResponse, full bool) (Page[T], error) {
	var page Page[T]
	resp := reply.response
	var root map[string]json.RawMessage
	if err := json.Unmarshal(reply.body, &root); err != nil || root == nil {
		return page, &UnexpectedResponseError{Message: "expected a page object", Response: resp,
			Err: safeParseCause(err)}
	}
	r := reader{response: resp}
	err := r.property(root["data"], reflect.ValueOf(&page.Items).Elem(), "Page", "data")
	if err != nil {
		return page, err
	}
	err = readMeta(root["meta"], r, full, &page)
	return page, err
}

func readMeta[T any](meta json.RawMessage, r reader, full bool, page *Page[T]) error {
	resp := r.response
	if len(meta) == 0 || string(meta) == "null" {
		return &MissingResponseFieldError{Message: "missing Page.meta", DataClass: "Page",
			Field: "meta", Response: resp}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(meta, &fields); err != nil {
		return &InvalidResponseFieldError{Message: "invalid Page.meta", DataClass: "Page",
			Field: "meta", Response: resp, Err: safeParseCause(err)}
	}
	members := map[string]*int{"last_page": &page.LastPage}
	if full {
		members["per_page"] = &page.PerPage
		members["current_page"] = &page.CurrentPage
		members["total"] = &page.Total
	}
	for name, dest := range members {
		if err := r.property(fields[name], reflect.ValueOf(dest).Elem(), "Page", "meta."+name); err != nil {
			return err
		}
	}
	return nil
}

func pageParams(perPage *int) url.Values {
	size := 25
	if perPage != nil {
		size = *perPage
	}
	return url.Values{"per_page": {strconv.Itoa(size)}}
}

func filter[T ~string](params url.Values, name string, items []T) {
	for _, value := range items {
		params.Add("filter["+name+"][]", string(value))
	}
}
