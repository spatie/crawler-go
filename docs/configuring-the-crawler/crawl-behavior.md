---
title: Concurrency & throttling
weight: 1
---

## Concurrency

To improve crawl speed, the package concurrently fetches 10 URLs by default. Set `Config.Concurrency = 1` to crawl sequentially. The value must be positive. It bounds active HTTP jobs, including retry waits and rendering. Parsing and callbacks run on the scheduler.

## Request delay

By default, there is no delay between responses. Set `Config.Delay = 150 * time.Millisecond` to pause after handling each result. Already-running requests can still finish during the pause. This is a response-processing delay, not a strict per-host request-start rate limit.

## Throttling

A `Throttle` takes precedence over `Delay`. `RecordResponseTime` receives the final HTTP attempt's duration. `Wait(ctx)` runs after each handled result and should honor cancellation. Instances belong to one active crawl.

### Fixed delay

```go
c.Throttle = crawler.FixedDelayThrottle{Delay: 150 * time.Millisecond}
```

### Adaptive throttle

```go
throttle, err := crawler.NewAdaptiveThrottle(50*time.Millisecond, 5*time.Second)
if err != nil {
    return err
}
c.Throttle = throttle
```

The delay is the average of the current delay and response latency, clamped to the bounds. The initial delay is the minimum. Invalid bounds return an error.

### Custom throttle

Implement `Wait(context.Context) error` and `RecordResponseTime(time.Duration)`. Return errors instead of silently swallowing cancellation.

## Default scheme

By default, start URLs without a scheme are prefixed with `https`. Set `Config.DefaultScheme = "http"` to change this. The normalized start URL is available from `BaseURL()`.
