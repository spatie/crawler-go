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

Store the queue again after each execution. The crawler continues based on the URLs and elapsed time in that queue. Passing a new queue starts a new crawl, without the previous crawl's limits.

Only serialize the queue after `Start` returns. Reapply your headers, filters and other configuration when creating the next crawler. These settings are not stored in the queue.
