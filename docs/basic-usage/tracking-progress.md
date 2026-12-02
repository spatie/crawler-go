---
title: Tracking progress
weight: 7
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

Queue counts survive resume. Success and failure counters cover the current execution. A noindex response consumes a crawl attempt and can contribute links, but does not increment `URLsCrawled`. Malformed discoveries increment failures without entering the queue, so these counters are not a queue accounting identity.

Progress in a response callback precedes adding that response's discoveries. Final progress includes them. Callbacks run serially, so you can keep application counters without a mutex if nothing outside the crawl accesses them concurrently.

## FinishReason

| Reason | Meaning |
| --- | --- |
| `Completed` | No work remains |
| `CrawlLimitReached` | A total or per-execution count limit was reached |
| `TimeLimitReached` | A total or per-execution time limit was reached |
| `Interrupted` | Context cancellation, a stop callback, or a returned crawl error |

Reaching a count limit reports that reason even if the last scheduled URL happened to empty the queue. `Completed` does not mean every URL succeeded. Check failures and the error returned by `Start`.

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
