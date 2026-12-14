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

Headers are added to the requests for the crawled site, including robots.txt and redirect hops. Like the other [credentials](#which-hosts-receive-credentials), they are not sent to other hosts. A `User-Agent` set this way is no secret, so it is sent to every host.

## Timeouts

Defaults are 10 seconds for connection establishment and 10 seconds for the whole HTTP request, including redirects and body reads:

```go
c.Client.Timeout = 30 * time.Second
transport := c.Client.Transport.(*http.Transport)
transport.DialContext = (&net.Dialer{Timeout: 5 * time.Second}).DialContext
```

The connection timeout limits how long to wait while connecting. The client timeout limits the entire request, including reading the response.

## Authentication

```go
c.Headers.Set("Authorization", "Bearer "+token)
```

For Basic authentication, set `Authorization` to `"Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))`, using `encoding/base64`. You can also use another token scheme in the header.

### Which hosts receive credentials

The values of `Headers` and `QueryParameters` are only sent to the crawled site: the host of the start URL, plus the hosts that `MatchWWW` and `IncludeSubdomains` add when the profile is `InternalURLs`. Pages on other hosts, whether a link or a redirect leads there, are requested without them. When the start URL uses `https`, they are not sent over plain `http` either.

If your credentials are also meant for other hosts, name them in `CredentialHosts`:

```go
c.Headers.Set("Authorization", "Bearer "+token)
c.CredentialHosts = []string{"api.example.com", "cdn.example.com"}
```

The `https` rule still applies to these hosts.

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

By default, the HTTP client uses the proxy settings from your environment.

## Cookies

The default client has a cookie jar. Seed cookies for their URL:

```go
u, err := url.Parse("https://example.com")
if err != nil {
    return err
}
c.Client.Jar.SetCookies(u, []*http.Cookie{{Name: "session_id", Value: "abc123", Secure: true}})
```

The cookie jar applies domain, path and secure-cookie rules. Mark the cookies of an `https` site `Secure`, as above, so that the jar never sends them over plain `http`. The default jar is shared by all hosts and kept for the duration of the crawl. To keep a site from filling it up, it stores at most 50 cookies per domain and 3,000 cookies in total. Only the first 50 `Set-Cookie` headers of a response are used, and cookies larger than 4,096 bytes are ignored. These limits also apply to cookies you seed into the default jar. Assign your own `http.CookieJar` to `Client.Jar` if you need different behavior. Like a browser, the default jar refuses a cookie that a site sets for a public suffix, such as `Domain=co.uk`, so one site cannot plant cookies for all others. Set `Client.Jar = nil` to disable persistence.

## Query parameters

```go
c.QueryParameters.Set("language", "nl")
```

These values are added to the requests for the crawled site, like the other [credentials](#which-hosts-receive-credentials), and overwrite query parameters with the same key. Setting query defaults re-encodes the query string, which can invalidate signed URLs. Without defaults, requests preserve the original encoding and order.

## Retrying failed requests

```go
c.Retries = 2
c.RetryDelay = 500 * time.Millisecond
```

The first value is the maximum number of retries per request. The delay increases linearly, so this example waits 500 ms, then 1000 ms. Connection errors and HTTP 5xx responses are retried. By default, there are no retries.

## HTTP middleware

You can wrap `Config.Client.Transport` with an `http.RoundTripper` to hook into requests and responses for logging, caching or modifying headers.

## Custom HTTP client options

The crawler uses Go's `http.Client` rather than Guzzle. You can replace `Config.Client`, or change its transport, timeouts, cookie jar and redirect policy.

## Redirects

The default client follows at most five redirects and records each destination.

A redirect is only followed when its target is within the crawl scope, just like a link to that URL would be: it must match an `AlwaysCrawl` pattern, or pass your profile (for example `InternalURLs`) and not match a `NeverCrawl` pattern. A redirect that leaves the scope is not requested. The redirecting URL is reported to `OnFailed` instead. If your site redirects between `example.com` and `www.example.com`, set `MatchWWW` on `InternalURLs`.

For no following:

```go
c.Client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
    return http.ErrUseLastResponse
}
```

The final URL is used as the base for extracting relative links.

## Streaming responses

Go always reads responses in bounded chunks. There is no separate streaming option. Callbacks receive the retained body as a byte slice.
