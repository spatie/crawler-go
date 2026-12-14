# Changelog

## v0.1.4

Fixes the issues from Anthropic's OSS Scanner report that also apply to the Go port, matching spatie/crawler 9.5.0. Some fixes change behavior:

- Only send `Headers` (except `User-Agent`) and `QueryParameters` to the start host, plus what `MatchWWW` and `IncludeSubdomains` admit, on every redirect hop and for robots.txt. Never send them over http on an https crawl. Add `Config.CredentialHosts` for extra hosts.
- Only follow a redirect when its target is in the crawl scope and at most 8192 bytes long. Otherwise the redirecting URL fails.
- Check patterns, profiles and robots rules against the normalized URL. Exclude URLs over 1024 bytes when `NeverCrawl` is set.
- Use the public suffix list in the default cookie jar, and cap its number and size of cookies.
- Make `Limit` cap the queue, and crawl one depth at a time when `MaxDepth` is set.
- Read robots.txt up to 500 KiB, and ignore a rule cut off at that limit.
- Report parser errors to `OnFailed` instead of returning them from `Start`. `FoundURLs` no longer includes malformed links.
- Resolve at most 8 MiB of URLs per page, exclude nested links from link text, and read CDATA in XML responses as text.
- Never render 3xx responses. Add `FinalURLRenderer`, implemented by `CloudflareRenderer`, so a rendered page that ends outside the crawl scope fails.
- Fix `InternalURLs` without a base host matching any host that ends in a dot.

## v0.1.2

- Add `Crawl(ctx, url, options...)` to configure and start a crawl in one call.
- Keep `New` and all configuration callbacks for reusable and resumable crawlers.
- Simplify the getting-started examples.

## v0.1.1

- Preserve query ordering, escape spelling and bare flags when no query defaults are configured.
- Include `www` when an internal crawl profile enables subdomains without `MatchWWW`.

## v0.1.0

First Go release of Spatie Crawler, ported from the PHP v9 API. Includes concurrent crawling, robots rules, callbacks and observers, response and resource extraction, resumable queues, request configuration, limits, retries, throttles and replaceable extension contracts.
