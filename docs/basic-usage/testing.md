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

The fake replaces the HTTP transport with responses from the map you provided. URLs not found in the map return a 404 response. It normalizes URLs, including trailing slashes. Missing robots.txt returns 404, which means no restrictions.

## Faking with custom status codes and headers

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

HTTP 4xx and 5xx responses go through `OnFailed`, just as real requests do.

Faked redirects are followed under the same rule as real ones: a redirect to a URL outside the crawl scope is not followed, and the redirecting URL is reported as failed.

## Testing limits and finish reasons

Set `MaxDepth = 1` to fetch the start URL and its direct links, but not grandchildren. Set `Limit = 1` and assert that `Start` returns `CrawlLimitReached`. `OnFinished` receives the same reason and final `Progress`.
