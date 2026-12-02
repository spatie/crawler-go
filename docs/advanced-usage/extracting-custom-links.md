---
title: Custom link extraction
weight: 2
---

You can customize link extraction by implementing `Parser`. `ExtractURLs` receives bounded body bytes and the final URL. It returns discoveries rather than modifying the queue directly:

```go
type MyParser struct{}

func (MyParser) ExtractURLs(body []byte, baseURL string) ([]crawler.ExtractedURL, error) {
    return []crawler.ExtractedURL{{
        URL: "https://example.com/page",
        LinkText: "Example page",
        ResourceType: crawler.Link,
    }}, nil
}
```

Set `c.Parser = MyParser{}`. For inline parsing, use `ParserFunc`. Parsers run serially on the scheduler. A parser error stops `Start` and is returned to the caller. A malformed reference should instead set `MalformedReason` on that `ExtractedURL`, so other discoveries can still be used.

Each discovery has `URL`, `LinkText`, `ResourceType` and `MalformedReason`. Return absolute HTTP(S) URLs, or delegate relative resolution to `LinkParser`. The crawler adds parent URL and depth, then applies scope, robots, limits and queue deduplication. An empty resource type becomes `Link`.

The default `LinkParser` extracts anchors, next/previous links and hreflang elements. Configure its `ResourceTypes` to include assets. A custom parser replaces it entirely, so delegate to `LinkParser.ExtractURLs` when you also want built-in discovery.

## Crawling sitemaps

```go
c.Parser = crawler.SitemapParser{}
```

Start at a sitemap URL. `SitemapParser` accepts namespaced XML sitemap indexes and URL sets, extracting direct `loc` children of `sitemap` and `url` elements. Non-HTTP locations and duplicates are ignored. Invalid XML returns an error. It does not treat image/video locations as page URLs, discover sitemap files automatically or decompress `.gz` files beyond HTTP content-encoding support.

Child locations increase depth by one, just like PHP. A parser applies to every fetched response. If an XML crawl reaches HTML pages and should continue parsing both, supply a parser that selects `SitemapParser` for XML and `LinkParser` for HTML.
