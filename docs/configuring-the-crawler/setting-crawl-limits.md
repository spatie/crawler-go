---
title: Limits
weight: 2
---

By default, the crawler continues until it has crawled every page it can find. This can cause issues in environments with time or resource limits.

## Crawl depth

You can limit how deep the crawler goes with `Config.MaxDepth`. A depth of 0 means only the start URL is crawled. A depth of 1 also includes pages it links to, and so on. The default is -1, meaning unlimited.

The depth of a page is the smallest number of links needed to reach it from the start URL. To guarantee this, the crawler waits for all requests of one depth to finish before it starts the requests of the next depth when a depth limit is set.

## URL length

Every queued URL is kept in memory until the crawl ends, so the crawl limits only bound the memory of a crawl when the length of a URL is bounded as well. URLs longer than 8192 bytes are not added to the queue, and a redirect to such a URL is not followed. The redirecting URL is reported as failed instead.

## Crawl and time limits

| Option | Meaning |
| --- | --- |
| `Limit` | Maximum URL attempts across executions using the same queue |
| `LimitPerExecution` | Maximum URL attempts in this execution |
| `TimeLimit` | Maximum elapsed time across executions using the same queue |
| `TimeLimitPerExecution` | Maximum elapsed time in this execution |

Limits default to -1, meaning unlimited. Zero stops the crawl immediately. Durations use `time.Duration` rather than integer seconds.

## Using the total crawl limit

```go
c.Queue = queue
c.Limit = 10
c.LimitPerExecution = 5
```

Reusing `queue` processes up to five URLs on the first execution, up to five on the second, and no more after the total reaches ten.

The total limit also caps the crawl queue. Once the URLs found so far fill it, newly found URLs are no longer added, because they would never be crawled.

## Using the current crawl limit

Set `LimitPerExecution` without a total `Limit` to process a fixed number of URLs with each execution. This is useful when [crawling across requests](/docs/crawler-go/v1/advanced-usage/crawling-across-requests).

## Using time limits

```go
c.Queue = queue
c.TimeLimit = time.Minute
c.TimeLimitPerExecution = 30 * time.Second
```

`TimeLimit` sets the maximum execution time across all executions. `TimeLimitPerExecution` sets it for a single crawl. Reaching a time limit cancels in-flight requests and leaves unfinished URLs pending.

## Combining limits

All limits can be combined to control the crawler. When a limit is reached, `Start` returns the corresponding [finish reason](/docs/crawler-go/v1/basic-usage/tracking-progress).
