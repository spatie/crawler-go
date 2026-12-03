---
title: Installation & setup
weight: 2
---

This package can be installed with Go modules:

```sh
go get github.com/spatie/crawler-go@v0.1.2
```

Requires Go 1.27 or later. No additional setup is needed for HTTP crawling. PHP and Laravel are not required.

If you want to crawl JavaScript rendered pages, you'll need a JavaScript renderer. The crawler ships with `CloudflareRenderer` for a compatible remote endpoint. You can also implement `Renderer`, or adapt a browser library with `RendererFunc`. See [JavaScript rendering](/docs/crawler-go/v1/advanced-usage/rendering-javascript).
