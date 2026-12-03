---
title: Graceful shutdown
weight: 6
---

When running the crawler as a long-lived CLI process, you may want to stop it cleanly with Ctrl+C or SIGTERM. Unlike PHP, the library does not install process-wide signal handlers. Pass a signal-aware context from your application:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
reason, err := c.Start(ctx)
if errors.Is(err, context.Canceled) {
    fmt.Println("Crawl interrupted", reason)
}
```

Import `context`, `os`, `os/signal`, `syscall` and `errors`. Cancellation stops new requests and cancels those in flight. Unfinished URLs return to pending. `OnFinished` receives `Interrupted`, and `Start` returns that reason with the context error.

For a graceful stop that lets in-flight requests finish, configure `ShouldStop`:

```go
c.ShouldStop = func(p crawler.Progress) bool {
    return p.URLsCrawled >= 100
}
```

This stops scheduling new requests, lets in-flight requests finish and returns `Interrupted` without an error. Use count limits when you need a strict attempt cap.

This is useful when [crawling across requests](/docs/crawler-go/v1/advanced-usage/crawling-across-requests). After `Start` returns, save the queue to resume later.
