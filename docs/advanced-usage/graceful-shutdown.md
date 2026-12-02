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

Import `context`, `os`, `os/signal`, `syscall` and `errors`. Adapt signals for your target platform. A cancellation stops new scheduling, cancels in-flight HTTP requests and releases unfinished claims to pending. `OnFinished` receives `Interrupted`, and `Start` returns `Interrupted` with the context error. It returns only after workers stop.

Custom renderers and transports must honor context cancellation. A callback or queue method that blocks can delay shutdown. SIGKILL and process crashes cannot run cleanup.

For a graceful stop that lets in-flight requests finish, configure `ShouldStop`:

```go
c.ShouldStop = func(p crawler.Progress) bool {
    return p.URLsCrawled >= 100
}
```

The callback is checked before scheduling each next request. It stops scheduling but drains active results, records their discoveries and finishes with `Interrupted` and no error. It can overshoot a progress threshold by the number of in-flight requests. Use count limits for a strict attempt cap.

After `Start` returns, save the queue to resume later. The library never replaces or restores your application's signal handlers.
