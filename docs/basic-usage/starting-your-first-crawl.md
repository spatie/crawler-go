---
title: Your first crawl
weight: 1
---

The simplest way to start crawling is to use callbacks:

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
reason, err := c.Start(ctx)
```

`Start` blocks until the crawl and its workers finish. It returns a `FinishReason` and an error. Per-URL HTTP, network and rendering failures go to `OnFailed` rather than making `Start` fail. Queue, parser and handler errors stop the crawl and are returned. Cancellation returns `Interrupted` and the context error.

The following callbacks are available in `Callbacks`:

```go
callbacks := crawler.Callbacks{
    OnWillCrawl: func(u crawler.CrawlURL) {},
    OnCrawled: func(r *crawler.Response, p crawler.Progress) {},
    OnFailed: func(f crawler.Failure, p crawler.Progress) {},
    OnFinished: func(reason crawler.FinishReason, p crawler.Progress) {},
}
```

Add multiple `Observer` values to receive every event in registration order. Callbacks run serially on the scheduler even when HTTP requests run concurrently. Keep them short. Results arrive in completion order, not discovery order.

Default concurrency is 10, robots rules are respected, and external URLs are in scope. Use a profile to restrict the crawl. Depth, count and time limits default to unlimited. Configure before starting and do not mutate shared configuration during a crawl. Do not run the same crawler or queue concurrently.
