---
title: JavaScript rendering
weight: 1
---

By default, the crawler will not execute JavaScript. Configure a `Renderer` to enable it.

## Configuring Browsershot

The Go crawler does not automatically start Browsershot. You can use [Browsershot Go](https://github.com/spatie/browsershot-go) through `RendererFunc`:

```go
func crawl(ctx context.Context) error {
    _, err := crawler.Crawl(ctx, "https://example.com", func(c *crawler.Config) {
        c.Renderer = crawler.RendererFunc(func(ctx context.Context, u string) ([]byte, error) {
            html, err := browsershot.URL(u).BodyHTML(ctx)
            return []byte(html), err
        })
    })
    return err
}
```

Install Browsershot's Node.js, Puppeteer and Chrome dependencies before using this renderer.

## Using Cloudflare Browser Rendering

The `CloudflareRenderer` sends a POST request with the URL and expects a JSON response containing a `content` field with the rendered HTML. Use a gateway with this response format:

```go
c.Renderer = crawler.CloudflareRenderer{
    Endpoint: "https://your-worker.example.com/render",
    Headers: http.Header{"Authorization": {"Bearer " + token}},
    Client: crawler.NewHTTPClient(),
}
```

You can pass a custom HTTP client to the renderer through its `Client` field.

When the response also contains a `url` field, the URL the browser ended at, `CloudflareRenderer` reports it to the crawler. See [the crawl scope of rendered pages](#the-crawl-scope-of-rendered-pages).

## Custom renderers

```go
c.Renderer = crawler.RendererFunc(func(ctx context.Context, u string) ([]byte, error) {
    return renderHTML(ctx, u)
})
```

Here `renderHTML` is your application's browser or remote-service call. You can also implement `Render(context.Context, string) ([]byte, error)` on a type. Renderers must support concurrent calls and context cancellation.

## The crawl scope of rendered pages

The renderer loads each page itself, so a redirect or a script can take its browser to another URL than the one the crawler requested. A renderer that implements `FinalURLRenderer` reports that URL:

```go
type FinalURLRenderer interface {
    crawler.Renderer
    RenderFinalURL(ctx context.Context, url string) (body []byte, finalURL string, err error)
}
```

When the final URL is outside the crawl scope, the page is reported to `OnFailed` instead of `OnCrawled`, just like a redirect the crawler would not follow. Otherwise `Response.FinalURL` becomes the final URL, and the links on the page are resolved against it. Renderers that only implement `Renderer` are trusted to stay in scope.

## Disabling JavaScript execution

A redirect response that was not followed, for example because the redirect policy stops at it, is not rendered, because the browser would follow it anyway.

Leave `Config.Renderer` nil to disable JavaScript execution. Only render trusted sites, or use a browser service with restricted network access.
