---
title: Respecting robots.txt
weight: 6
---

By default, the crawler respects robots.txt, meta robots tags and X-Robots-Tag response headers. Parsing is done by [spatie/robots-txt-go](https://github.com/spatie/robots-txt-go).

## Ignoring robots rules

Set `Config.IgnoreRobots = true` to disable robots.txt access checks and document noindex/nofollow enforcement. The default is false. This does not enable link-level rel=nofollow following, which has its own option.

## Accepting nofollow links

```go
c.Parser = crawler.LinkParser{FollowNofollow: true}
```

The default link parser rejects rel attributes containing `nofollow`. Enabling link following does not override document-level nofollow when robots enforcement is enabled.

## Custom user agent

`Config.UserAgent` defaults to `*`. `Headers.Set("User-Agent", value)` takes precedence for both HTTP requests and robots.txt decisions. Use the same identity that the website's user-agent-specific rules expect.

## Fetching and document directives

Robots.txt is cached per origin for one execution. It uses the configured HTTP client, headers and query defaults, but not page retries, observers, MIME filtering or JavaScript rendering. Reads are capped at 2 MiB. Like PHP, failed robots requests impose no rules, except context cancellation stops the crawl. Always-crawl rules bypass robots.txt.

Unlike PHP's single seed robots file, the Go crawler reads each scheduled origin's own robots.txt. Redirect hops and browser subresources do not receive separate robots checks. Crawl-delay is not used automatically. Configure a throttle explicitly.

Meta and header semantics follow the Robots TXT Go package. Generic document directives apply through its default `*` identity, matching PHP Crawler. Noindex suppresses successful notifications but can still contribute links. Nofollow suppresses discoveries. Empty or MIME-filtered bodies skip document directives, matching PHP.
