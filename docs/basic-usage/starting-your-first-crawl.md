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

Import `context`, `fmt` and `github.com/spatie/crawler-go`. `Crawl` returns when the crawl finishes. Individual request failures go to `OnFailed`. Errors that stop the crawl are returned to the caller.

The following callbacks are available in `Callbacks`:

```go
callbacks := crawler.Callbacks{
    OnWillCrawl: func(u crawler.CrawlURL) {},
    OnCrawled: func(r *crawler.Response, p crawler.Progress) {},
    OnFailed: func(f crawler.Failure, p crawler.Progress) {},
    OnFinished: func(reason crawler.FinishReason, p crawler.Progress) {},
}
```

Each callback except `OnWillCrawl` receives a `Progress` value with live crawl statistics. See [tracking progress](/docs/crawler-go/v1/basic-usage/tracking-progress) for details.

The `OnFinished` callback also receives a `FinishReason` that tells you why the crawl stopped.

You can register multiple observers with callbacks of the same type. They run serially in the order they were added.
