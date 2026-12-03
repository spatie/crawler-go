# Changelog

## v0.1.2

- Add `Crawl(ctx, url, options...)` to configure and start a crawl in one call.
- Keep `New` and all configuration callbacks for reusable and resumable crawlers.
- Simplify the getting-started examples.

## v0.1.1

- Preserve query ordering, escape spelling and bare flags when no query defaults are configured.
- Include `www` when an internal crawl profile enables subdomains without `MatchWWW`.

## v0.1.0

First Go release of Spatie Crawler, ported from the PHP v9 API. Includes concurrent crawling, robots rules, callbacks and observers, response and resource extraction, resumable queues, request configuration, limits, retries, throttles and replaceable extension contracts.
