---
title: Custom request handlers
weight: 3
---

The crawler uses two handlers to process HTTP results, one for fulfilled requests and one for failed requests. You can replace these with your own functions to customize how responses and errors are processed.

## Custom fulfilled handler

```go
c.FulfilledHandler = func(ctx context.Context, r *crawler.Response, next func() error) error {
    r.Header.Set("X-Processed-By", "my-handler")
    return next()
}
```

Call `next` once to keep the normal observer notifications and link extraction, or omit it to replace that processing.

## Custom failed handler

```go
c.FailedHandler = func(ctx context.Context, f crawler.Failure, next func()) error {
    fmt.Println("Request failed", f.URL, f.Err)
    next()
    return nil
}
```

Failures include the original error and a response when available. Both handlers can return an error to stop the crawl.
