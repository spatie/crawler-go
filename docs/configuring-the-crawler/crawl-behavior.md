---
title: Concurrency & throttling
weight: 1
---

## Concurrency

To improve the speed of the crawl, the package concurrently crawls 10 URLs by default. You can change this using `Config.Concurrency`. Set it to 1 to crawl sequentially.

## Request delay

By default, there is no delay. If you get rate limited when crawling too aggressively, set `Config.Delay = 150 * time.Millisecond` to pause after handling each result. Already-running requests can still finish during the pause.

## Throttling

For more control over request pacing, you can use a `Throttle`. When set, it takes precedence over `Delay`.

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

The adaptive throttle adjusts the delay based on how fast the server responds. The delay is the average of the current delay and response latency, clamped to the configured bounds.

### Custom throttle

You can create your own throttle by implementing `Wait(context.Context) error` and `RecordResponseTime(time.Duration)`.

## Default scheme

By default, start URLs without a scheme are prefixed with `https`. Set `Config.DefaultScheme = "http"` to change this. The normalized start URL is available from `BaseURL()`.
