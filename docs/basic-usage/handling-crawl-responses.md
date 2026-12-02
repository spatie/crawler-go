---
title: Crawl responses
weight: 2
---

When a URL is successfully crawled, your callback or observer receives a `Response`. Its body is retained as a bounded byte slice, and its headers use Go's `http.Header`:

```go
fmt.Println(r.URL, r.Status, string(r.Body))
fmt.Println(r.Header.Get("Content-Type"))
fmt.Println(r.FoundOnURL, r.LinkText, r.Depth, r.ResourceType)
fmt.Println(r.IsSuccessful(), r.IsRedirect(), r.WasRedirected())
fmt.Println(r.FinalURL, r.RedirectHistory)
```

`CrawlURL` preserves the first discovery's URL, parent, link text, depth and resource type. The response has no live HTTP body to close. It remains usable after the callback returns. Treat it as read-only in observers so later observers see the same data.

## Transfer statistics

`r.Statistics` reports total transfer `Duration`, `DownloadedBytes` and `RemoteAddr`. `DNSLookup`, `Connect`, `TLSHandshake` and `TimeToFirstByte` are pointers to measured `time.Duration` values. They are nil when unavailable, for example on reused connections or faked responses. `Duration` includes redirect hops and bounded body reads, not retry waits or JavaScript rendering. Downloaded bytes count retained decompressed bytes, not wire traffic.

Exact request-wire size and separate redirect duration are not available. The Go port does not invent values for them.

## Redirect history

`RedirectHistory` lists followed destinations, including the final URL but not the original. Relative links resolve against `FinalURL`. The default client follows up to five redirects. Customize `Config.Client.CheckRedirect` to change this or return `http.ErrUseLastResponse` to expose 3xx responses without following them.

## Using the DOM crawler

`DOM()` returns a [goquery](https://github.com/PuerkitoBio/goquery) document for CSS queries:

```go
doc, err := r.DOM()
if err != nil {
    return err
}
title := doc.Find("title").First().Text()
fmt.Println(title)
```

Parsing is on demand. Keep the returned document if you want to query it repeatedly. Body bytes are not charset-transcoded by the crawler.
