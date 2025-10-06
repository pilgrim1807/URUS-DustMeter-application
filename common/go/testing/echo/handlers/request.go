package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"

	echo "github.com/labstack/echo/v4"
	"urus.city/projects/ecomon2/common/testing/m"
)

// M ...
type M = m.M

// RecOpts ...
type RecOpts struct {
	body          io.Reader
	contextValues map[string]interface{}
}

// RecOption ...
type RecOption = func(*RecOpts)

// WithJSON ...
func WithJSON(j M) RecOption {
	return func(opts *RecOpts) {
		bs, err := json.Marshal(j)
		if err != nil {
			panic(fmt.Sprintf("failed to serialize M to JSON: %v", err))
		}
		opts.body = bytes.NewReader(bs)
	}
}

// WithContextValue ...
func WithContextValue(k string, v interface{}) RecOption {
	return func(opts *RecOpts) {
		if opts.contextValues == nil {
			opts.contextValues = map[string]interface{}{}
		}
		opts.contextValues[k] = v
	}
}

// Request ...
func Request(method string, handler echo.HandlerFunc, params M, options ...RecOption) (*httptest.ResponseRecorder, error) {
	e := echo.New()

	opts := RecOpts{}
	for _, optfn := range options {
		optfn(&opts)
	}

	req := httptest.NewRequest(method, "/", opts.body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	names, values := []string{}, []string{}
	for n, v := range params {
		names = append(names, n)
		values = append(values, fmt.Sprintf("%v", v))
	}
	c.SetParamNames(names...)
	c.SetParamValues(values...)

	for k, v := range opts.contextValues {
		c.Set(k, v)
	}

	err := handler(c)
	return rec, err
}

// MToJSON ...
func MToJSON(m m.M) string {
	bs, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	return string(bs)
}
