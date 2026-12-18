package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type service struct {
	client *Client
}

// Client is the plunk API client.
// Do not instantiate this client with Client. Use the New method instead.
type Client struct {
	httpClient *http.Client
	common     service
	baseURL    string
	secretKey  string
	publicKey  string

	Contacts *contactService
	Tracker  *trackerService
}

// New creates and returns a new Client from a slice of Option.
func New(options ...Option) *Client {
	config := defaultClientConfig()

	for _, option := range options {
		option.apply(config)
	}

	client := &Client{
		httpClient: config.httpClient,
		secretKey:  config.secretKey,
		publicKey:  config.publicKey,
		baseURL:    config.baseURL,
	}

	client.common.client = client
	client.Contacts = (*contactService)(&client.common)
	client.Tracker = (*trackerService)(&client.common)
	return client
}

// newRequest appends a slash-prefixed API path to the configured base URL.
func (client *Client) newRequest(ctx context.Context, key, method, uri string, body any) (*http.Request, error) {
	var buf io.ReadWriter
	if body != nil {
		buf = &bytes.Buffer{}
		enc := json.NewEncoder(buf)
		enc.SetEscapeHTML(false)
		err := enc.Encode(body)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, client.baseURL+uri, buf)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	return req, nil
}

func (client *Client) newRequestWithSecretKey(ctx context.Context, method, uri string, body any) (*http.Request, error) {
	return client.newRequest(ctx, client.secretKey, method, uri, body)
}

func (client *Client) newRequestWithPublicKey(ctx context.Context, method, uri string, body any) (*http.Request, error) {
	return client.newRequest(ctx, client.publicKey, method, uri, body)
}

// addURLParams adds urls parameters to an *http.Request
func (client *Client) addURLParams(request *http.Request, params map[string]string) *http.Request {
	q := request.URL.Query()
	for key, value := range params {
		q.Add(key, value)
	}
	request.URL.RawQuery = q.Encode()
	return request
}

// do carries out an HTTP request and returns a Response
func (client *Client) do(req *http.Request) (*Response, error) {
	if req == nil {
		return nil, fmt.Errorf("%T cannot be nil", req)
	}

	httpResponse, err := client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = httpResponse.Body.Close() }()

	return client.newResponse(httpResponse)
}

func doJSON[T any](client *Client, request *http.Request) (*T, *Response, error) {
	response, err := client.do(request)
	if err != nil {
		return nil, response, err
	}
	result := new(T)
	if err := json.Unmarshal(*response.Body, result); err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// newResponse converts an *http.Response to *Response
func (client *Client) newResponse(httpResponse *http.Response) (*Response, error) {
	if httpResponse == nil {
		return nil, fmt.Errorf("%T cannot be nil", httpResponse)
	}

	resp := new(Response)
	resp.HTTPResponse = httpResponse

	buf, err := io.ReadAll(resp.HTTPResponse.Body)
	if err != nil {
		return nil, err
	}
	resp.Body = &buf

	return resp, resp.Error()
}
