---
title: Using observers
weight: 3
---

For more structured crawl handling, create a type that implements `Observer` instead of using callbacks:

```go
type MyObserver struct{}

func (MyObserver) WillCrawl(u crawler.CrawlURL) {}
func (MyObserver) Crawled(r *crawler.Response, p crawler.Progress) {
    fmt.Println(r.URL, r.Status, p.URLsProcessed())
}
func (MyObserver) Failed(f crawler.Failure, p crawler.Progress) {
    fmt.Println(f.URL, f.FoundOnURL, f.ResourceType, f.Err)
}
func (MyObserver) Finished(reason crawler.FinishReason, p crawler.Progress) {
    fmt.Println(reason, p.URLsCrawled, p.URLsFailed)
}
```

Pass instances through `Config.Observers`. You can also embed `crawler.Callbacks` in your observer to inherit no-op methods and override only what you need.

## Using multiple observers

```go
c.Observers = []crawler.Observer{
    MyObserver{},
    crawler.Callbacks{OnCrawled: func(r *crawler.Response, p crawler.Progress) {
        fmt.Println("Also crawled", r.URL)
    }},
}
```

All observers run serially in registration order. `OnWillCrawl` runs before scheduling a URL's first attempt, not once per retry. Failures carry discovery metadata and, when available, an HTTP response and transfer statistics. Observers are notification hooks, not durable output acknowledgements. Save results separately from crawl checkpoints.
