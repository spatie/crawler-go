---
title: Crawling across requests
weight: 4
---

Use `LimitPerExecution` to break a long crawl across multiple HTTP requests. This is useful in serverless environments or when you want to avoid timeouts. See [limits](/docs/crawler-go/v1/configuring-the-crawler/setting-crawl-limits) for all options.

## Initial request

Create a queue and pass it to the crawler. New discoveries fill it while responses are processed. When `Start` returns, serialize and store the queue:

```go
queue := crawler.NewMemoryQueue()
c, err := crawler.New("https://example.com", func(c *crawler.Config) {
    c.Queue = queue
    c.LimitPerExecution = 10
})
if err != nil {
    return err
}
_, err = c.Start(ctx)
if err != nil {
    return err
}
checkpoint, err := json.Marshal(queue)
```

## Subsequent requests

```go
queue := crawler.NewMemoryQueue()
if err := json.Unmarshal(checkpoint, queue); err != nil {
    return err
}
c, err := crawler.New("https://example.com", func(c *crawler.Config) {
    c.Queue = queue
    c.LimitPerExecution = 10
})
if err != nil {
    return err
}
_, err = c.Start(ctx)
```

Store `json.Marshal(queue)` again after the execution. The queue preserves original discoveries, processed identities and elapsed time. It does not store headers, credentials, filters or results. Reapply desired settings and keep a queue associated with its original seed in your application.

Do not serialize or share a queue during an active crawl. Save it only after `Start` has returned and workers have stopped. Interrupted claims are pending again. The JSON decoder also recovers saved active entries as pending. Only one execution can own a queue at once.

In-memory JSON checkpoints are snapshots, not crash-safe transactions. A process crash before saving loses progress since the previous snapshot and may repeat requests and output. Queue completion and application output are not one transaction. Use a custom persistent queue if you need different durability, and make output idempotent.
