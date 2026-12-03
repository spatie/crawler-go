---
title: Introduction
weight: 1
---

This package provides a crawler for links on a website. Under the hood, Go's HTTP client and goroutines crawl multiple URLs concurrently.

Because the crawler can use a JavaScript renderer, it can crawl JavaScript rendered sites. Use a remote `CloudflareRenderer` or supply your own `Renderer`.

Here's a quick example:

```go
func crawl(ctx context.Context) error {
    _, err := crawler.Crawl(ctx, "https://example.com", func(c *crawler.Config) {
        c.Observers = []crawler.Observer{crawler.Callbacks{
            OnCrawled: func(r *crawler.Response, p crawler.Progress) {
                fmt.Printf("%s: %d\n", r.URL, r.Status)
            },
        }}
    })
    return err
}
```

Import `context`, `fmt` and `github.com/spatie/crawler-go`. Examples return errors to the caller and use its context for cancellation.

Or collect all URLs on a site:

```go
func collectURLs(ctx context.Context) ([]crawler.CrawledURL, error) {
    c, err := crawler.New("https://example.com", func(c *crawler.Config) {
        c.Profile = crawler.InternalURLs{BaseURL: "https://example.com"}
        c.MaxDepth = 3
    })
    if err != nil {
        return nil, err
    }
    return c.FoundURLs(ctx)
}
```

## We got badges

[![Latest version](https://img.shields.io/github/v/release/spatie/crawler-go?style=flat-square)](https://github.com/spatie/crawler-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/crawler-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/crawler-go/actions/workflows/ci.yml)
