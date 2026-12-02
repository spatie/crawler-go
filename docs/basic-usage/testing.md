---
title: Testing
weight: 6
---

The crawler provides a `FakeTransport` that lets you test crawl logic without making real HTTP requests:

```go
c.Client.Transport = crawler.FakeTransport{
    "https://example.com/": {
        Body: `<a href="/about">About</a>`,
    },
    "https://example.com/about": {
        Body: "About page",
    },
}
```

Use this in the configuration callback passed to `New`, then call `Start` or `FoundURLs` as usual. All public interfaces still run, including profiles, parsers, observers and handlers.

## How faking works

The fake replaces the HTTP transport. Unmatched URLs return 404 and never access the network. Missing robots.txt also returns 404, which means no restrictions. Keys use `URLKey` normalization, including trailing slashes. Do not register conflicting normalized keys. Fakes are immutable during a crawl.

The default fake status is 200 with `text/html`. Set `Status`, `Header` or `Err` for other responses:

```go
c.Client.Transport = crawler.FakeTransport{
    "https://example.com/": {
        Status: 403,
        Body: "Forbidden",
        Header: http.Header{"Content-Type": {"text/plain"}},
    },
}
```

Unlike the PHP fake, HTTP 4xx/5xx still go through `OnFailed`, just as real requests do. The real `http.Client` handles fake redirects and cookie jars. Fakes do not produce network phase timings. Use `httptest.Server` for real redirect, timeout, cookie, retry and cancellation tests.

## Testing limits and finish reasons

Set `MaxDepth = 1` to fetch the start URL and its direct links, but not grandchildren. Set `Limit = 1` and assert that `Start` returns `CrawlLimitReached`. `OnFinished` receives the same reason and final `Progress`.

Run the package tests and examples with `go test -race ./...`. Use `go vet ./...`, `go mod tidy -diff` and `go mod verify` for the remaining checks.
