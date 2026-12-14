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

The default link parser rejects rel attributes containing the case-sensitive substring `nofollow`, including values such as `prefixnofollowSuffix`. Values such as `NOFOLLOW` and `NoFollow` are not rejected. Enabling link following does not override document-level nofollow when robots enforcement is enabled.

## Custom user agent

`Config.UserAgent` defaults to `*`. `Headers.Set("User-Agent", value)` takes precedence for both HTTP requests and robots.txt decisions. Use the same identity that the website's user-agent-specific rules expect.

Unlike PHP's single seed robots file, the Go crawler reads each origin's own robots.txt. A robots.txt is only requested for an origin once a URL on it is allowed by your [crawl scope](/docs/crawler-go/v1/basic-usage/filtering-urls), so no request is sent to a start URL that your profile or `NeverCrawl` patterns refuse. To add a delay between requests, configure a [throttle](/docs/crawler-go/v1/configuring-the-crawler/crawl-behavior).

Only the first 500 KiB of a `robots.txt` file is read. Rules beyond that limit, including a line that crosses it, are ignored.
