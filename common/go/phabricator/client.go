package phabricator

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-playground/form"
	"github.com/pkg/errors"
)

const (
	baseURLPath = "/api/"
)

type Client struct {
	baseURL *url.URL
	client  *http.Client

	common service

	Token string

	Differential *Differential
	Harbormaster *Harbormaster
	Diffusion    *Diffusion
}

type service struct {
	client *Client
}

type result struct {
	*Error
	Result interface{} `json:"result"`
}

type PHID struct {
	PHID string `json:"phid"`
}

type editorResult struct {
	Object       PHID   `json:"object"`
	Transactions []PHID `json:"transcations"`
}

type editorRequest struct {
	ObjectIdentifier string              `form:"objectIdentifier"`
	Transcations     []map[string]string `form:"transactions"`
}

type Error struct {
	ErrorCode string `json:"error_code"`
	ErrorInfo string `json:"error_info"`
}

func NewClient(host string, token string) (*Client, error) {
	url, err := url.Parse(host)
	if err != nil {
		return nil, err
	}

	url.Path = baseURLPath
	c := &Client{
		baseURL: url,
		client:  http.DefaultClient,
	}

	c.common = service{c}
	c.Token = token

	c.Differential = (*Differential)(&c.common)
	c.Harbormaster = (*Harbormaster)(&c.common)
	c.Diffusion = (*Diffusion)(&c.common)

	return c, nil
}

func (c *Client) newEditorRequest(urlStr string, er *editorRequest) (*http.Request, error) {
	enc := form.NewEncoder()
	values, err := enc.Encode(er)
	if err != nil {
		return nil, errors.Wrap(err, "editorRequest encoding failed")
	}

	return c.newRequest("POST", urlStr, values)
}

func (c *Client) newRequest(method, urlStr string, values url.Values) (*http.Request, error) {
	values.Add("api.token", c.Token)

	if !strings.HasSuffix(c.baseURL.Path, "/") {
		return nil, fmt.Errorf("BaseURL must have a trailing slash, but %q does not", c.baseURL)
	}
	u, err := c.baseURL.Parse(urlStr)
	if err != nil {
		return nil, errors.Wrap(err, "url parse failed")
	}

	req, err := http.NewRequest(method, u.String(), strings.NewReader(values.Encode()))
	if err != nil {
		return nil, errors.Wrap(err, "creating request failed")
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return req, nil
}

func (c *Client) Do(ctx context.Context, req *http.Request, v interface{}) error {
	req = req.WithContext(ctx)

	resp, err := c.client.Do(req)
	if err != nil {

		select {
		case <-ctx.Done():
			return errors.Wrap(ctx.Err(), "failed to execute a request")
		default:
		}

		return errors.Wrap(err, "failed to execute a request")
	}

	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return err
	}

	res := &result{
		Result: v,
	}

	err = json.NewDecoder(resp.Body).Decode(res)
	if err != nil {
		return errors.Wrap(err, "failed decoding a body")
	}

	if res.Error != nil && res.Error.ErrorCode != "" {
		return res.Error
	}

	return nil
}

func checkResponse(r *http.Response) error {
	if c := r.StatusCode; 200 <= c && c <= 299 {
		return nil
	}

	body, _ := ioutil.ReadAll(r.Body)

	return fmt.Errorf("request failed with status: %d, body: %s", r.StatusCode, string(body))
}

func (e *Error) Error() string {
	return e.ErrorInfo
}
