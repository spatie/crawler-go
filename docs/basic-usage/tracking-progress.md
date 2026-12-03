---
title: Tracking progress
weight: 6
---

The crawler provides real-time progress through `Progress` and reports why a crawl stopped through `FinishReason`.

## Progress

Every `Crawled`, `Failed` and `Finished` callback receives these values:

| Field | Meaning |
| --- | --- |
| `URLsCrawled` | Successful, indexable responses in this execution |
| `URLsFailed` | Failures, including malformed discoveries, in this execution |
| `URLsProcessed()` | `URLsCrawled + URLsFailed` |
| `URLsFound` | Total unique URLs accepted into the queue |
| `URLsPending` | Queued and in-flight URLs not completed yet |

Success and failure counters cover the current execution. Queue counts survive when you resume a crawl.

## FinishReason

| Reason | Meaning |
| --- | --- |
| `Completed` | No work remains |
| `CrawlLimitReached` | A total or per-execution count limit was reached |
| `TimeLimitReached` | A total or per-execution time limit was reached |
| `Interrupted` | Context cancellation, a stop callback, or a returned crawl error |

The `OnFinished` callback also receives the finish reason. `Completed` means no work remains, not that every URL succeeded.

## Using progress in observers

```go
c.Observers = []crawler.Observer{crawler.Callbacks{
    OnCrawled: func(r *crawler.Response, p crawler.Progress) {
        fmt.Printf("[%d/%d] %s\n", p.URLsProcessed(), p.URLsFound, r.URL)
    },
    OnFinished: func(reason crawler.FinishReason, p crawler.Progress) {
        fmt.Println(reason, p.URLsCrawled, p.URLsFailed)
    },
}}
```
