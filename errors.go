package rocketreach

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// APIError is a non-2xx response from the API. Use errors.As to inspect the
// status, for example to treat 401/403 as a bad key, 402 as out of credits,
// 404 as not found and 429 as rate limited.
type APIError struct {
	StatusCode int
	// Message is the error body's "detail", "message" or "error" field, or
	// the start of the raw body when it has none.
	Message string
	Body    []byte
	Header  http.Header
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// ReadResponse reads and closes the body of a raw client response. A transport
// error is returned as is and a non-2xx status as an *APIError. It takes the
// raw methods' results directly:
//
//	body, header, err := rocketreach.ReadResponse(c.GetAccount(ctx))
func ReadResponse(resp *http.Response, err error) ([]byte, http.Header, error) {
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    apiMessage(body),
			Body:       body,
			Header:     resp.Header,
		}
	}
	return body, resp.Header, nil
}

// apiMessage extracts a human-readable message from an error body.
func apiMessage(body []byte) string {
	var m map[string]any
	if json.Unmarshal(body, &m) == nil {
		for _, k := range []string{"detail", "message", "error"} {
			if v, ok := m[k]; ok {
				return fmt.Sprint(v)
			}
		}
	}
	s := strings.TrimSpace(string(body))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	if s == "" {
		return "(empty response body)"
	}
	return s
}
