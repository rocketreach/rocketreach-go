# rocketreach-go

A Go client for the [RocketReach API](https://rocketreach.co/api), generated from its [OpenAPI spec](https://docs.rocketreach.co).

```sh
go get github.com/rocketreach/rocketreach-go
```

Requires Go 1.26 or newer. API reference: [pkg.go.dev](https://pkg.go.dev/github.com/rocketreach/rocketreach-go).

## Usage

```go
import "github.com/rocketreach/rocketreach-go"

c, err := rocketreach.New(os.Getenv("ROCKETREACH_API_KEY"))
if err != nil {
	return err
}

// Raw methods return *http.Response; ReadResponse turns non-2xx into *APIError.
body, _, err := rocketreach.ReadResponse(c.GetAccount(ctx))

var apiErr *rocketreach.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusPaymentRequired {
	// out of credits
}
```

`New` sets up:

- the production base URL (`rocketreach.DefaultBaseURL`)
- the `Api-Key` header
- an HTTP client with a 60s timeout that retries HTTP 429, honoring `Retry-After`. If the wait would outlast the timeout, you get the 429 back as an `*APIError` instead.
- removal of `null` fields from JSON request bodies (nullable spec fields are generated without `omitempty`, and the API rejects some explicit nulls)

It also protects the API key:

- **Its own transport, with TLS 1.2 or newer.** Nothing else in your program can weaken it, for example by switching off certificate checks on the shared `http.DefaultTransport`.
- **No cross-host redirects.** Redirects are followed only when the scheme and host stay the same. Go's client would otherwise resend `Api-Key` to the new host. Any other redirect comes back as an `*APIError`.
- **No plain http.** It refuses to send the key over `http://`, except to `localhost` and loopback addresses for local development.

Override the defaults with options:

```go
c, err := rocketreach.New(key,
	rocketreach.WithBaseURL("http://localhost:8000/api/v2/"),
	rocketreach.WithUserAgent("my-app/1.0"),
	rocketreach.WithTimeout(10*time.Second),
)
```

`WithHTTPClient` replaces the whole HTTP client, including its retries, transport and redirect policy. If you use it, build the client from `rocketreach.NewRetryTransport(rocketreach.NewTransport(), n)` and set `CheckRedirect: rocketreach.CheckRedirect` to keep these protections. The plain-http check stays on regardless.

Every operation has a raw method (`GetAccount`) and a typed one on the client from `NewWithResponses` (`GetAccountWithResponse`). The typed ones decode into the generated structs, but they fail when the live API's response differs from the spec. The raw methods with `ReadResponse` always give you the body.

Request types, like `APISearchInput` for `CreatePersonSearch`, are in `client.gen.go`. Search it for the operation you want.

## Versions

Releases follow [semantic versioning](https://semver.org). Before v1.0.0, a minor version can include breaking changes.

## Support

This repository only receives releases. It doesn't take issues or pull requests. For help with the library or the API, contact us through the [RocketReach help center](https://knowledgebase.rocketreach.co).

## License

[MIT](LICENSE)
