package rocketreach

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// NewTransport returns the HTTP transport New uses: the same settings as
// http.DefaultTransport, but a separate instance with TLS 1.2 or newer.
//
// Using a transport of our own means nothing else in the process can weaken
// the client after it's built, for example by switching off certificate
// checks on the shared http.DefaultTransport. Proxies set in HTTPS_PROXY and
// friends are still honored. They tunnel TLS end to end, so they can't read
// requests unless the machine also trusts their certificate authority.
func NewTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}
}

// CheckRedirect is the redirect policy of the client New builds. It follows a
// redirect only when the scheme and host stay the same. For any other
// redirect it returns the 3xx response unfollowed, which ReadResponse reports
// as an *APIError.
//
// Go's http.Client copies custom headers like Api-Key to the redirect target,
// so following a redirect to another host, or from https to http, would hand
// that host the API key. If you pass your own client with WithHTTPClient, set
// its CheckRedirect to this.
func CheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if orig := via[0].URL; req.URL.Scheme != orig.Scheme || req.URL.Host != orig.Host {
		return http.ErrUseLastResponse
	}
	return nil
}

// requireTLS refuses to send the API key in clear text. Plain http is allowed
// only to loopback hosts, for running against a local API.
func requireTLS(req *http.Request) error {
	if req.URL.Scheme == "https" {
		return nil
	}
	host := req.URL.Hostname()
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("rocketreach: refusing to send the API key unencrypted to %s://%s; use https", req.URL.Scheme, req.URL.Host)
}
