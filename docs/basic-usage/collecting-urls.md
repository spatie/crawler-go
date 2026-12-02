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

This returns a slice of `CrawledURL` values. Each has `URL`, `Status`, `FoundOnURL`, `LinkText`, `Depth` and `ResourceType`. A failure has its HTTP status when available, or 0 for network and malformed-URL failures. Failed URLs retain their real depth.

`ResourceType` defaults to `Link`. When you enable [resource extraction](/docs/crawler-go/v1/configuring-the-crawler/extracting-resources), results include the resource type for each discovered asset. Deduplication is by normalized URL, not resource type. First discovery wins.

Any observers you've registered will still be called alongside URL collection. Collection retains all result URLs in memory, but not their response bodies. For large crawls, save each response through an observer instead.
