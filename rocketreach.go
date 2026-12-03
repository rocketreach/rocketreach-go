// Package rocketreach is a Go client for the RocketReach API
// (https://rocketreach.co/api).
//
// The client in client.gen.go is generated from the published OpenAPI spec
// (https://docs.rocketreach.co/openapi/index.yaml). New wraps
// it with what every caller needs: the production base URL, API key auth,
// retries on HTTP 429 and a fix for null request fields.
//
//	c, err := rocketreach.New(os.Getenv("ROCKETREACH_API_KEY"))
//	if err != nil {
//		return err
//	}
//	body, _, err := rocketreach.ReadResponse(c.GetAccount(ctx))
//
// Each operation has a raw method (GetAccount) returning *http.Response and a
// typed one on ClientWithResponses (GetAccountWithResponse). The typed
// variants fail when the live API's response shape drifts from the spec, so
// prefer the raw methods with ReadResponse when you only need the JSON.
package rocketreach

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the production RocketReach API.
	DefaultBaseURL = "https://api.rocketreach.co/api/v2"

	// DefaultTimeout is the per-request timeout of the HTTP client New builds.
	DefaultTimeout = 60 * time.Second

	// DefaultMaxRetries is how many times New's client retries a request that
	// got HTTP 429.
	DefaultMaxRetries = 3

	// DefaultUserAgent is sent unless WithUserAgent overrides it.
	DefaultUserAgent = "rocketreach-go"
)

// New returns a client for the RocketReach API authenticated with apiKey.
//
// By default it talks to DefaultBaseURL with an HTTP client that:
//
//   - times out after DefaultTimeout (change it with WithTimeout)
//   - retries 429s (see RetryTransport)
//   - uses its own transport with TLS 1.2 or newer (see NewTransport)
//   - doesn't follow redirects to another host or scheme (see CheckRedirect)
//
// It drops null fields from JSON request bodies (see StripNulls), and it
// refuses to send the API key over plain http except to localhost.
//
// Options apply after the defaults, so WithBaseURL, WithUserAgent and
// WithTimeout override them. WithHTTPClient replaces the whole HTTP client:
// its retries, transport and redirect policy are then the caller's to set up.
func New(apiKey string, opts ...ClientOption) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("rocketreach: API key is empty")
	}
	defaults := []ClientOption{
		WithHTTPClient(&http.Client{
			Timeout:       DefaultTimeout,
			Transport:     NewRetryTransport(NewTransport(), DefaultMaxRetries),
			CheckRedirect: CheckRedirect,
		}),
		WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			if err := requireTLS(req); err != nil {
				return err
			}
			req.Header.Set("Api-Key", apiKey)
			req.Header.Set("User-Agent", DefaultUserAgent)
			return StripNulls(req)
		}),
	}
	return NewClient(DefaultBaseURL, append(defaults, opts...)...)
}

// NewWithResponses is New for the typed *WithResponse methods.
func NewWithResponses(apiKey string, opts ...ClientOption) (*ClientWithResponses, error) {
	c, err := New(apiKey, opts...)
	if err != nil {
		return nil, err
	}
	return &ClientWithResponses{ClientInterface: c}, nil
}

// WithTimeout sets the per-request timeout of the HTTP client New builds,
// keeping its retries, transport and redirect policy. Apply it after any
// WithHTTPClient: it needs the client to be an *http.Client, and copies it
// rather than changing it in place.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) error {
		hc, ok := c.Client.(*http.Client)
		if !ok {
			return fmt.Errorf("rocketreach: WithTimeout needs an *http.Client, have %T", c.Client)
		}
		cp := *hc
		cp.Timeout = d
		c.Client = &cp
		return nil
	}
}

// WithUserAgent sets the User-Agent header, e.g. "rocketreach-cli/v1.2.3".
func WithUserAgent(ua string) ClientOption {
	return WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", ua)
		return nil
	})
}
