// Package client provides HTTP JSON-compatible client supports builder-like interface,
// immutability during setup, automatic marshaling/unmarshaling content including JSON-errors description support.
package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

var (
	// ErrBadRequest reflects 400 error code
	ErrBadRequest = errors.New("bad request")

	// ErrUnauthorized reflects 401 error code
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden reflects 403 error code
	ErrForbidden = errors.New("forbidden")

	// ErrNotFound reflects 404 error code
	ErrNotFound = errors.New("not found")

	// ErrMethodNotAllowed reflects 405 error code
	ErrMethodNotAllowed = errors.New("method not allowed")

	// ErrDataConflict reflects 409 error code
	ErrDataConflict = errors.New("data conflict")

	// ErrServerError reflects 500 error code
	ErrServerError = errors.New("server error")

	// ErrNotImplemented reflects 501 error code
	ErrNotImplemented = errors.New("not implemented")

	// ErrTemporaryUnavailable reflects 503 error code
	ErrTemporaryUnavailable = errors.New("service temporary unavailable")
)

// UnexpectedError reflects all other cases.
type UnexpectedError struct {
	HttpCode int
}

func (e UnexpectedError) Error() string {
	return fmt.Sprintf("unexpected error (http code=%v)", e.HttpCode)
}

// Format type reflects transaction data format
type Format uint8

const (
	// FormatBinary stands for binary data which actually means no postprocessing
	// like JSON unmarshaling
	FormatBinary Format = iota

	// FormatJSON stands for JSON format for transaction data which means
	// Do() method will attempt to unmarshal response with JSON unmarshaler
	FormatJSON
)

// Client type
type Client struct {
	uri     string
	headers http.Header
	format  Format
	method  string
	cli     *http.Client
}

// New creates new Client object
func New() Client {
	return NewWithClient(http.DefaultClient)
}

// NewWithClient creates new Client object with http.Client passed
func NewWithClient(cli *http.Client) Client {
	return Client{
		cli:     cli,
		headers: make(http.Header),
	}
}

// Copy performs safe copy of client object
func (c Client) Copy() Client {
	newHeaders := make(http.Header)
	for k := range c.headers {
		newHeaders[k] = make([]string, len(c.headers[k]))
		copy(newHeaders[k], c.headers[k])
	}

	return Client{
		uri:     c.uri,
		headers: newHeaders,
		format:  c.format,
		method:  c.method,
		cli:     c.cli,
	}
}

// Base method sets base URI for further requests
func (c Client) Base(uri string) Client {
	c.uri = uri
	return c.Copy()
}

// SetHeader sets header to HTTP Request with http.Header.Set
func (c Client) SetHeader(name, value string) Client {
	new := c.Copy()
	new.headers.Set(name, value)
	return new
}

// BasicAuth sets Basic auth method and correspoding headers
func (c Client) BasicAuth(username, password string) Client {
	auth := username + ":" + password
	b64encoded := base64.StdEncoding.EncodeToString([]byte(auth))

	return c.SetHeader("Authorization", "Basic "+b64encoded)
}

// UserAgent sets User-Agent header for further requests
func (c Client) UserAgent(name string) Client {
	return c.SetHeader("User-Agent", name)
}

// SetFormat allows to specify what content type is expected to be used
// within transaction
func (c Client) SetFormat(f Format) Client {
	c.format = f
	return c.Copy()
}

// Binary threats client to handle binary (actually without any additional handling) request/responses
func (c Client) Binary() Client {
	return c.
		SetFormat(FormatBinary)
}

// JSON threats client to handle JSON request/responses
func (c Client) JSON() Client {
	return c.
		SetFormat(FormatJSON).
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json")
}

// BearerAuth sets Bearer auth method and corresponding headers
// for further requests
func (c Client) BearerAuth(token string) Client {
	return c.SetHeader("Authorization", "Bearer "+token)
}

// OAuth sets OAuth auth method and corresponding headers
// for further requests
func (c Client) OAuth(token string) Client {
	return c.SetHeader("Authorization", "OAuth "+token)
}

// Path sets path for further requests
func (c Client) Path(path string, args ...interface{}) Client {
	baseURL, baseErr := url.Parse(c.uri)
	pathURL, pathErr := url.Parse(fmt.Sprintf(path, args...))
	if baseErr == nil && pathErr == nil {
		c.uri = baseURL.ResolveReference(pathURL).String()
	}
	return c.Copy()
}

// Get sets GET method and path for further requests
func (c Client) Get(path string, args ...interface{}) Client {
	c.method = "GET"
	return c.Path(path, args...)
}

// Post sets POST method and path for further requests
func (c Client) Post(path string, args ...interface{}) Client {
	c.method = "POST"
	return c.Path(path, args...)
}

// Put sets PUT method and path for further requests
func (c Client) Put(path string, args ...interface{}) Client {
	c.method = "PUT"
	return c.Path(path, args...)
}

// Delete sets DELETE method and path for further requests
func (c Client) Delete(path string, args ...interface{}) Client {
	c.method = "DELETE"
	return c.Path(path, args...)
}

// Options sets OPTIONS method and path for further requests
func (c Client) Options(path string, args ...interface{}) Client {
	c.method = "OPTIONS"
	return c.Path(path, args...)
}

// Request prepares http.Request for further requests
func (c Client) Request(payload interface{}) (*http.Request, error) {
	return c.RequestWithContext(context.Background(), payload)
}

// RequestWithContext prepares http.Request for further requests with ability to set context
func (c Client) RequestWithContext(ctx context.Context, payload interface{}) (*http.Request, error) {
	var payloadReader io.Reader

	if payload != nil {
		switch c.format {
		case FormatJSON:
			p, err := json.Marshal(payload)
			if err != nil {
				return nil, err
			}
			payloadReader = bytes.NewReader(p)
		case FormatBinary:
			switch out := payload.(type) {
			case []byte:
				payloadReader = bytes.NewReader(out)
			case *[]byte:
				payloadReader = bytes.NewReader(*out)
			case io.Reader:
				payloadReader = out
			default:
				return nil, errors.Errorf("only []byte, *[]byte and io.Reader are supported to be used as payload but %T passed", out)
			}
		}
	}

	return http.NewRequestWithContext(ctx, c.method, c.uri, payloadReader)
}

// DoResponse makes Do call and returns http.Response object without any additional magic
func (c Client) DoResponse(payload interface{}) (*http.Response, error) {
	return c.DoResponseWithContext(context.Background(), payload)
}

// DoResponseWithContext makes Do call with context and returns http.Response object without any additional magic
func (c Client) DoResponseWithContext(ctx context.Context, payload interface{}) (*http.Response, error) {
	req, err := c.RequestWithContext(ctx, payload)
	if err != nil {
		return nil, err
	}
	req.Header = c.headers

	return c.cli.Do(req)
}

// DoWithContext performs the request with ability to set context
func (c Client) DoWithContext(ctx context.Context, payload interface{}, result interface{}, errResult interface{}) error {
	resp, err := c.DoResponseWithContext(ctx, payload)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return err
	}

	// if status code < 400, i.e. ok statuses and redirects
	if resp.StatusCode < http.StatusBadRequest {
		if resp.StatusCode == http.StatusNoContent || resp.ContentLength == 0 || result == nil {
			return nil
		}

		switch c.format {
		case FormatJSON:
			return json.NewDecoder(resp.Body).Decode(result)
		default:
			switch out := result.(type) {
			case *[]byte:
				*out, err = ioutil.ReadAll(resp.Body)
				if err != nil {
					return err
				}
			case io.Writer:
				_, err := io.Copy(out, resp.Body)
				if err != nil {
					return err
				}
			default:
				return errors.Errorf("only *[]byte and io.Writer are supported to fill by binary handler but %T passed", out)
			}
		}
		return nil
	}

	if errResult != nil {
		err = json.NewDecoder(resp.Body).Decode(errResult)
		if err != nil {
			responsePayload, _ := ioutil.ReadAll(resp.Body)
			log.Debugf("cant parse response body: `%s`", string(responsePayload))
			return err
		}
	}

	switch resp.StatusCode {
	case http.StatusBadRequest:
		return ErrBadRequest
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusForbidden:
		return ErrForbidden
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusMethodNotAllowed:
		return ErrMethodNotAllowed
	case http.StatusConflict:
		return ErrDataConflict
	case http.StatusInternalServerError:
		return ErrServerError
	case http.StatusNotImplemented:
		return ErrNotImplemented
	case http.StatusServiceUnavailable:
		return ErrTemporaryUnavailable
	}

	return UnexpectedError{resp.StatusCode}
}

// Do performs request
func (c Client) Do(payload interface{}, result interface{}, errResult interface{}) error {
	return c.DoWithContext(context.Background(), payload, result, errResult)
}

func IsValidationError(err error) bool {
	return errors.Is(err, ErrBadRequest)
}
