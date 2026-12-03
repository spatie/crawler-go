---
title: Configuring requests
weight: 4
---

Configure requests in the callback passed to `New`. The crawler uses `net/http`, so you can inject an ordinary `*http.Client`, cookie jar or transport without a package-specific adapter.

## User agent

By default, the crawler identifies itself as `*`. Set `c.UserAgent = "MyBot/1.0"` to change this. An explicit `User-Agent` header takes precedence and is also used for robots.txt decisions.

## Extra headers

```go
c.Headers.Set("Accept-Language", "en-US")
c.Headers.Set("X-Custom-Header", "value")
```

Headers reach every initial request, including robots.txt. Be careful with credentials when external links are in scope. Go's client strips standard sensitive headers on redirects to unrelated domains according to its own policy, not a blanket same-origin rule. Arbitrary secret headers need your own redirect policy.

## Timeouts

Defaults are 10 seconds for connection establishment and 10 seconds for the whole HTTP request, including redirects and body reads:

```go
c.Client.Timeout = 30 * time.Second
transport := c.Client.Transport.(*http.Transport)
transport.DialContext = (&net.Dialer{Timeout: 5 * time.Second}).DialContext
```

`Start(ctx)` propagates its context to every HTTP request and renderer. A custom renderer must impose its own timeout or honor a deadline in the crawl context.

## Authentication

```go
c.Headers.Set("Authorization", "Bearer "+token)
```

For Basic authentication, set `Authorization` to `"Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))`, using `encoding/base64`. The header approach also supports custom token schemes. The crawler rejects embedded credentials in URLs. Keep secrets out of logs and source control.

## SSL verification

TLS verification is enabled. Prefer configuring a custom certificate pool for staging. If you must disable verification in a trusted test environment, configure `TLSClientConfig` on a cloned transport with `tls.Config{InsecureSkipVerify: true}`. Never use this for untrusted or production sites.

## Proxy

```go
proxyURL, err := url.Parse("http://proxy-server:8080")
if err != nil {
    return err
}
c.Client.Transport.(*http.Transport).Proxy = http.ProxyURL(proxyURL)
```

The default cloned Go transport uses environment proxy settings. An explicit proxy owns its destination and DNS policy.

## Cookies

The default client has a cookie jar. Seed cookies for their URL:

```go
u, err := url.Parse("https://example.com")
if err != nil {
    return err
}
c.Client.Jar.SetCookies(u, []*http.Cookie{{Name: "session_id", Value: "abc123"}})
```

The jar applies domain, path and secure-cookie rules. Set `Client.Jar = nil` to disable persistence, or provide your own jar.

## Query parameters

```go
c.QueryParameters.Set("language", "nl")
```

Without query defaults, requests preserve the original query string, including key order, escape spelling and bare flags. This matters for signed URLs.

Defaults overwrite existing values with the same key, including on robots.txt requests. They do not change stored queue identities and are not reattached to redirect targets. Other query keys are preserved, but configuring defaults re-encodes the entire query with Go's `url.Values.Encode`, which sorts keys. Use headers rather than query strings for secrets where possible.

## Retrying failed requests

```go
c.Retries = 2
c.RetryDelay = 500 * time.Millisecond
```

The default is no retries. Network/request errors and HTTP 5xx responses are retried, not 4xx. Delay increases linearly, so this example waits 500 ms then 1000 ms. All attempts for a URL use one crawl-budget slot. Cancellation interrupts retry waits. No automatic Retry-After handling is added.

## HTTP middleware

Implement `http.RoundTripper` and wrap `Config.Client.Transport` for request and response hooks, logging, caching or tracing. Go has no Guzzle middleware names or untyped client-option map. Transports can run concurrently and must honor the request context. A middleware returning a response must set its body and headers correctly. The crawler closes bodies after bounded reads.

## Redirects

The default client follows at most five redirects and records each destination. For no following:

```go
c.Client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
    return http.ErrUseLastResponse
}
```

Scope and robots checks apply to scheduled URLs, not redirect hops. Use `CheckRedirect` for stricter policies.

## Streaming responses

HTTP bodies are always streamed into a bounded byte slice and closed. There is no separate streaming option or raw streaming-body callback. Callbacks receive retained bytes, and no body remains open after fetching.
