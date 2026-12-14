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

When using observers, the resource type is available through `Response.ResourceType`. Failed requests expose it through `Failure.ResourceType`.

## Base href support

Links and resources respect the `<base href>` tag. If a page contains `<base href="https://example.com/assets/">`, relative URLs resolve against that base instead of the page URL.

Every relative URL repeats the base, so `LinkParser` resolves at most 8 MiB of URLs per page. Links and resources beyond that are skipped.

## Malformed URLs

When the crawler encounters a malformed URL, such as `href="https:///invalid"`, it reports it through `OnFailed` or your observer. The error contains the reason the URL could not be parsed.

## Resource types in collected URLs

When using `FoundURLs`, each `CrawledURL` includes its resource type.
