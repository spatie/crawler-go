---
title: Custom crawl queue
weight: 5
---

When crawling a site, the crawler stores URLs in a queue. The default is `MemoryQueue`, which supports JSON snapshots between executions.

## URL normalization

`URLKey` supplies the PHP queue's deduplication rules:

- Lowercase scheme and hostname
- Remove HTTP port 80 and HTTPS port 443
- Strip trailing slashes except the root slash
- Remove empty query strings and fragments

The original URL is preserved for HTTP requests and observer notifications. Only the deduplication key uses the normalized form. Consider using `URLKey` in custom queues to avoid duplicate requests.

## Required operations

```go
type Queue interface {
    Add(crawler.CrawlURL) error
    Claim() (crawler.CrawlURL, bool, error)
    Complete(crawler.CrawlURL) error
    Release(crawler.CrawlURL) error
    Counts() (crawler.QueueCounts, error)
    Elapsed() (time.Duration, error)
    AddElapsed(time.Duration) error
}
```

For very large sites, you may want to store the queue elsewhere, for example in a database. Set `Config.Queue` to your implementation.

`Add` stores unseen URLs. `Claim` reserves a pending URL, `Complete` marks it processed, and `Release` returns it to pending. `Counts` supplies [progress statistics](/docs/crawler-go/v1/basic-usage/tracking-progress). `Elapsed` and `AddElapsed` keep track of total crawl time.

`Claim` should return the pending URLs in the order they were added, like `MemoryQueue` does, and a released URL should be claimed again before later ones. The [depth limit](/docs/crawler-go/v1/configuring-the-crawler/setting-crawl-limits) relies on this order to crawl a site one depth at a time.

Only one crawl may use a queue at a time. A persistent implementation is responsible for recovering unfinished claims after a process crash.
