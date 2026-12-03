---
title: Crawl responses
weight: 2
---

When a URL is successfully crawled, your callback or observer receives a `Response`. This provides access to the status, body, headers and crawl information:

```go
fmt.Println(r.URL, r.Status, string(r.Body))
fmt.Println(r.Header.Get("Content-Type"))
fmt.Println(r.FoundOnURL, r.LinkText, r.Depth, r.ResourceType)
fmt.Println(r.IsSuccessful(), r.IsRedirect(), r.WasRedirected())
fmt.Println(r.FinalURL, r.RedirectHistory)
```

The body is a byte slice. You do not need to close it.

## Transfer statistics

Each response includes transfer statistics in `r.Statistics`. `Duration`, `DownloadedBytes` and `RemoteAddr` describe the transfer. `DNSLookup`, `Connect`, `TLSHandshake` and `TimeToFirstByte` return pointers to Go durations, or nil when unavailable, for example on faked responses.

## Redirect history

When the crawler follows redirects, you can inspect the chain through `RedirectHistory`. It includes the final URL but not the original URL. `WasRedirected()` reports whether the history is nonempty.

The crawler follows up to five redirects by default. Use `Config.Client.CheckRedirect` to change this, or return `http.ErrUseLastResponse` to disable redirect following.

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
