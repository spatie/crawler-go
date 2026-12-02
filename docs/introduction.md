---
title: Introduction
weight: 1
---

This package provides a crawler for links on a website. Under the hood, Go's HTTP client and goroutines crawl multiple URLs concurrently.

Because the crawler can use a JavaScript renderer, it can crawl JavaScript rendered sites. Use a remote `CloudflareRenderer` or supply your own `Renderer`.

Here's a quick example:

```go
c, err := crawler.New("https://example.com", func(c *crawler.Config) {
    c.Observers = []crawler.Observer{crawler.Callbacks{
        OnCrawled: func(r *crawler.Response, p crawler.Progress) {
            fmt.Printf("%s: %d\n", r.URL, r.Status)
        },
    }}
})
if err != nil {
    return err
}
_, err = c.Start(ctx)
```

Examples use the import `github.com/spatie/crawler-go`, standard library imports as shown, and a caller-provided `context.Context` named `ctx`. Handle returned errors in your application. The README contains a complete program.

Or collect all URLs on a site with `c.FoundURLs(ctx)`. Configure `InternalURLs` and `MaxDepth` to restrict the crawl. Observers still run during collection.

Start with [installation and setup](/docs/crawler-go/v1/installation-setup), then [your first crawl](/docs/crawler-go/v1/basic-usage/starting-your-first-crawl).

## We got badges

[![Latest version](https://img.shields.io/github/v/release/spatie/crawler-go?style=flat-square)](https://github.com/spatie/crawler-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/crawler-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/crawler-go/actions/workflows/ci.yml)
