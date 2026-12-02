---
title: Custom request handlers
weight: 3
---

The crawler uses fulfilled and failed handlers to process HTTP results. You can replace either with a function that receives a `next` callback for built-in processing. This replaces PHP subclassing at the actual execution boundary.

## Custom fulfilled handler

```go
c.FulfilledHandler = func(ctx context.Context, r *crawler.Response, next func() error) error {
    r.Header.Set("X-Processed-By", "my-handler")
    return next()
}
```

The handler runs after fetching and optional rendering, before observer notifications and extraction. It can change body or headers, call `next` to retain normal behavior, or omit `next` to replace that behavior entirely. Omitting it suppresses built-in successful notifications and discoveries. Do not change URL identity or discovery metadata. Call `next` at most once.

## Custom failed handler

```go
c.FailedHandler = func(ctx context.Context, f crawler.Failure, next func()) error {
    fmt.Println("Request failed", f.URL, f.Err)
    next()
    return nil
}
```

Failures include the original error and a bounded response when available. For HTTP failures, use `errors.As` with `*crawler.HTTPError` to inspect the status. A failed handler cannot turn a failure into a retry. Configure retries on `Config` or use a custom transport.

Both handlers run serially on the scheduler and can return an error to stop the crawl. Other unfinished claims are released before `Start` returns. The handled URL is already terminal in the queue. Keep durable result storage separate from queue completion. There is no exactly-once guarantee between a handler, checkpoint and application output.
