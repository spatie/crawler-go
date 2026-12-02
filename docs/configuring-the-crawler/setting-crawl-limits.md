---
title: Limits
weight: 2
---

By default, the crawler continues until it has crawled every page it can find. This can cause issues in environments with time or resource limits.

## Crawl depth

Set `Config.MaxDepth = 2` to limit how deep the crawler goes. Depth 0 fetches only the start URL. Depth 1 also fetches its direct links. The default -1 is unlimited. URLs at the maximum depth are fetched, but their children are not queued. First discovery wins, which need not be the shortest path during a concurrent crawl.

## Crawl and time limits

| Option | Meaning |
| --- | --- |
| `Limit` | Maximum URL attempts across executions using the same queue |
| `LimitPerExecution` | Maximum URL attempts in this execution |
| `TimeLimit` | Maximum elapsed time across executions using the same queue |
| `TimeLimitPerExecution` | Maximum elapsed time in this execution |

Limits default to -1. Zero is a real limit. Durations use `time.Duration`, not integer seconds. When limits combine, the tighter remaining budget wins.

## Using the total crawl limit

```go
c.Queue = queue
c.Limit = 10
c.LimitPerExecution = 5
```

Reusing `queue` processes up to five URLs on the first execution, up to five on the second, and no more after the total reaches ten. Every claimed job reserves its slot before it starts, so concurrency does not overshoot the configured limit. Retries are part of one job.

Successful requests, failures and noindex responses consume slots. URLs refused before fetching do not consume this execution's slots. The total budget on a resumed queue uses its processed count, including entries skipped after a policy change. Cancelled unfinished claims return to pending and can be attempted again.

## Using time limits

```go
c.Queue = queue
c.TimeLimit = time.Minute
c.TimeLimitPerExecution = 30 * time.Second
```

Elapsed time includes initialization, callbacks, retries and delays. The queue stores it after `Start` returns. A process crash can lose the latest execution's elapsed time. Limits cancel in-flight HTTP work and return unfinished claims to pending. They do not wait for requests to finish normally. Custom transports and renderers must honor context cancellation, and blocking callbacks can delay shutdown.

Combine count, depth and time limits as needed. See [crawling across requests](/docs/crawler-go/v1/advanced-usage/crawling-across-requests) for storing the queue.
