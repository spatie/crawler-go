---
title: Your first crawl
weight: 1
---

The simplest way to start crawling is to use callbacks:

```go
func crawl(ctx context.Context) error {
    reason, err := crawler.Crawl(ctx, "https://example.com", func(c *crawler.Config) {
        c.Observers = []crawler.Observer{crawler.Callbacks{
            OnCrawled: func(r *crawler.Response, p crawler.Progress) {
                fmt.Printf("%s: %d\n", r.URL, r.Status)
            },
        }}
    })
    if err != nil {
        return err
    }
    fmt.Println(reason)
    return nil
}
```

Import `context`, `fmt` and `github.com/spatie/crawler-go`. `Crawl` combines `New` and `Start`, accepting the same configuration callbacks. Keep `New` when you need a reusable crawler or a queue that can resume across executions.

`Crawl` blocks until the crawl and its workers finish. It returns a `FinishReason` and an error. Per-URL HTTP, network and rendering failures go to `OnFailed` rather than making `Crawl` fail. Queue, parser and handler errors stop the crawl and are returned. Cancellation returns `Interrupted` and the context error. Invalid constructor configuration also returns `Interrupted` and an error.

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
