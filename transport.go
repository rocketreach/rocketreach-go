package rocketreach

import (
	"net/http"
	"strconv"
	"time"
)

// RetryTransport retries requests that get HTTP 429, honoring Retry-After and
// otherwise backing off exponentially (1s, 2s, 4s, … capped at 30s). Requests
// whose body can't be rewound (no GetBody) are not retried. When the wait
// would outlast the request's deadline, the 429 response is returned as is.
type RetryTransport struct {
	Base       http.RoundTripper
	MaxRetries int

	// sleep is overridable in tests.
	sleep func(d time.Duration, done <-chan struct{}) bool
}

// NewRetryTransport wraps base (a fresh NewTransport if nil) so 429s are
// retried up to maxRetries times.
func NewRetryTransport(base http.RoundTripper, maxRetries int) *RetryTransport {
	if base == nil {
		base = NewTransport()
	}
	return &RetryTransport{Base: base, MaxRetries: maxRetries, sleep: sleepCtx}
}

// RoundTrip implements http.RoundTripper.
func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// A body we can't rewind can't be replayed, so don't retry it.
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	sleep := t.sleep
	if sleep == nil {
		sleep = sleepCtx
	}

	for attempt := 0; ; attempt++ {
		resp, err := t.Base.RoundTrip(req)
		if err != nil || resp.StatusCode != http.StatusTooManyRequests || attempt >= t.MaxRetries || !replayable {
			return resp, err
		}
		wait := retryDelay(resp.Header.Get("Retry-After"), attempt)
		// If the wait would outlast the request's deadline (which includes
		// http.Client.Timeout), retrying can only end in a timeout. Return
		// the 429 instead, so the caller sees a rate limit and its
		// Retry-After rather than "context deadline exceeded".
		if deadline, ok := req.Context().Deadline(); ok && time.Until(deadline) <= wait {
			return resp, nil
		}
		resp.Body.Close()

		if !sleep(wait, req.Context().Done()) {
			return nil, req.Context().Err()
		}
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req = req.Clone(req.Context())
			req.Body = body
		}
	}
}

func retryDelay(header string, attempt int) time.Duration {
	if s, err := strconv.Atoi(header); err == nil && s >= 0 {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(header); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	d := time.Second << attempt
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}

func sleepCtx(d time.Duration, done <-chan struct{}) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-done:
		return false
	}
}
