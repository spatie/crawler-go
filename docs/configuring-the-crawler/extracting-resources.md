---
title: Extracting resources
weight: 3
---

By default, the crawler only extracts links from each page. It can also extract images, scripts, stylesheets and Open Graph images. This is useful for broken asset checks or building an inventory of a site's resources.

## Extracting specific resource types

```go
c.Parser = crawler.LinkParser{
    ResourceTypes: []crawler.ResourceType{crawler.Image, crawler.Stylesheet},
}
```

Links are always included. The available types are:

| Type | What it extracts |
| --- | --- |
| `Link` | `<a href>`, `<link rel="next/prev">`, `<link hreflang>` |
| `Image` | `<img src>` and `<img data-src>` |
| `Script` | `<script src>` and `<link rel="modulepreload">` |
| `Stylesheet` | `<link rel="stylesheet">`, `<link type="text/css">`, `<link as="style">` |
| `OpenGraphImage` | `<meta property="og:image">` and `<meta property="twitter:image">` |

## Extracting all resource types

```go
c.Parser = crawler.LinkParser{ResourceTypes: []crawler.ResourceType{
    crawler.Image, crawler.Script, crawler.Stylesheet, crawler.OpenGraphImage,
}}
```

## Resource types in observers

Successes expose `r.ResourceType`. Failures expose `f.ResourceType`, `f.FoundOnURL`, `f.LinkText` and `f.Depth`. Broken images with 404 responses go through `OnFailed`, not `OnCrawled`. When collecting URLs, each `CrawledURL` also has its resource type.

Assets share the crawl's profile, robots checks and limits. External CDN assets may need an always-crawl rule or a wider profile. Deduplication is by URL, so the first resource type found wins. CSS imports, image srcset and arbitrary browser subresources are not discovered.

## Base href support

Links and resources respect the first parsable `<base href>`. Relative URLs otherwise resolve against the final HTTP URL after redirects. Fragments are removed and dot segments are resolved.

## Malformed URLs

Malformed HTTP references produce `Failure` notifications with the raw URL and a diagnostic error. They do not suppress the containing page or enter the queue. Within one document, references deduplicate by URL and resource type. Non-HTTP references are ignored. Link text is capped at 4000 UTF-8 bytes.
