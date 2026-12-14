---
title: Collecting URLs
weight: 4
---

The most common use case is to collect all URLs on a site. The `FoundURLs` method makes this easy:

```go
c, err := crawler.New("https://example.com", func(c *crawler.Config) {
    c.Profile = crawler.InternalURLs{BaseURL: "https://example.com"}
    c.MaxDepth = 3
})
if err != nil {
    return err
}
urls, err := c.FoundURLs(ctx)
```

This returns a slice of `CrawledURL` values. Each has `URL`, `Status`, `FoundOnURL`, `LinkText`, `Depth` and `ResourceType`.

The `ResourceType` field defaults to `Link`. When you enable [resource extraction](/docs/crawler-go/v1/configuring-the-crawler/extracting-resources), collected URLs include the appropriate resource type for each discovered asset.

Malformed URLs are never requested, so they are not included in the result of `FoundURLs`. They are still reported to `OnFailed`.

Any observers or callbacks you've registered will still be called alongside URL collection.
