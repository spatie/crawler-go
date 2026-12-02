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

Query ordering, path case and non-default ports remain significant. Original URLs are preserved for HTTP requests and observer notifications. First discovery wins, including its parent, text, depth and resource type. A custom queue should use the same helper if it wants the same URL identity rules.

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

`Add` inserts only unseen identities and preserves terminal identities for deduplication. `Claim` atomically reserves one pending URL, returning false when none remains. `Complete` makes a claim terminal. `Release` returns it to pending after cancellation. `Counts` reports total found, pending including active, and processed. `Elapsed` and `AddElapsed` persist cumulative execution time.

Set `Config.Queue` to your implementation. Queue methods run only on the scheduler, not in HTTP workers. Backend errors stop the crawl and are returned. The built-in queue rejects completion or release of an unclaimed URL.

A persistent implementation owns locking, crash recovery, atomic operations and storage lifecycle. Only one scheduler may own a queue at once. Context cancellation waits for HTTP workers before releasing unfinished claims, but cannot cancel a blocking queue method. Queue completion, discovery insertion and result output are separate operations, not an atomic durable transaction.
