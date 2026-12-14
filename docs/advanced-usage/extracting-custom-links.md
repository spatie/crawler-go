---
title: Custom link extraction
weight: 2
---

You can customize how links are extracted from a page by implementing `Parser`. The `ExtractURLs` method returns a slice of `ExtractedURL` values:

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

Each `ExtractedURL` has these fields:

- `URL`, the discovered absolute URL
- `LinkText`, the optional text content of the link
- `ResourceType`, the type of resource
- `MalformedReason`, an optional reason to report the URL as malformed

By default, `LinkParser` extracts anchors, next/previous links and hreflang elements. When [resource extraction](/docs/crawler-go/v1/configuring-the-crawler/extracting-resources) is enabled, it also extracts assets.

The built-in link parser and `Response.DOM` read a response as XML when its `Content-Type` is an XML type (`application/xml`, `text/xml` or another `+xml` type apart from XHTML) or when it starts with an XML declaration, also after a byte order mark or whitespace. The text of CDATA sections is then never taken for links. The sitemap parser always reads XML.

Like PHP, link extraction skips non-HTTP(S) URLs and paths containing the case-sensitive substring `/tel:`. This path exclusion does not apply to extracted assets, query strings or percent-encoded colons.

When `ExtractURLs` returns an error, that page is reported to `OnFailed` instead of `OnCrawled`, and the crawl continues. The built-in parsers return errors for documents they cannot parse, such as HTML nested more than 512 elements deep or malformed XML.

Set `c.Parser = MyParser{}` to use your custom parser. Use `ParserFunc` for a function-based implementation.

## Crawling sitemaps

```go
c.Parser = crawler.SitemapParser{}
```

Start at a sitemap URL. The built-in parser supports sitemap indexes and URL sets. To continue following links on HTML pages as well, supply a parser that selects `SitemapParser` for XML and `LinkParser` for HTML.
