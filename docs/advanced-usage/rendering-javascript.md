---
title: JavaScript rendering
weight: 1
---

By default, the crawler will not execute JavaScript. Configure a `Renderer` to enable it. Renderers run concurrently with HTTP jobs, after a successful, nonempty, MIME-allowed response. They must be safe for concurrent use and honor context cancellation.

## Using Cloudflare Browser Rendering

`CloudflareRenderer` sends a POST request with `{"url": "..."}` to a compatible gateway and expects JSON with a `content` field containing rendered HTML. This matches PHP's gateway contract, not every Cloudflare API endpoint:

```go
c.Renderer = crawler.CloudflareRenderer{
    Endpoint: "https://your-worker.example.com/render",
    Headers: http.Header{"Authorization": {"Bearer " + token}},
    Client: crawler.NewHTTPClient(),
}
```

The default HTTP timeout is 10 seconds. `MaxResponseSize` limits the JSON envelope and defaults to 2 MiB. Non-2xx responses, invalid JSON and oversized envelopes return errors. The crawler reports rendering errors as per-URL failures while retaining the original response metadata.

## Configuring a local browser

Unlike PHP, Go does not install or automatically start Browsershot. Adapt a browser library using `RendererFunc`, or implement `Renderer` directly. Keep the browser dependency and its process lifecycle in your application. This keeps plain HTTP users free of browser dependencies and avoids requiring PHP or Node just to crawl links.

## Custom renderers

```go
c.Renderer = crawler.RendererFunc(func(ctx context.Context, u string) ([]byte, error) {
    return renderHTML(ctx, u)
})
```

Here `renderHTML` is your application's browser or remote-service call. It must bound its allocations and honor the context. Configure its own request timeout or put a deadline on the crawl context. The crawler truncates returned HTML to `MaxResponseSize`, but cannot undo memory allocated by a renderer.

HTTP status, final URL, redirects and transfer statistics remain those of the initial HTTP fetch. Rendered content supplies DOM parsing, document robots directives and discovered links. If the browser navigates elsewhere, that new location is not automatically represented by `FinalURL`.

## Disabling JavaScript execution

Leave `Config.Renderer` nil. Configuration is fixed before a crawl starts. To change settings, create a new crawler, optionally reusing its queue.

## Browser safety

Only render trusted sites or use a network-isolated browser service. Scripts, frames, WebSockets and subresources can reach the browser host's network. A crawl profile is not a browser firewall. Keep Chromium's sandbox enabled, and do not forward crawl credentials to unrelated origins. The remote service owns browser authentication, sandboxing and network isolation.
