---
title: Filtering URLs
weight: 5
---

By default, the crawler will crawl every URL it finds, including links to external sites. You can control which URLs are crawled using a profile.

## Scope helpers

```go
c.Profile = crawler.InternalURLs{
    BaseURL: "https://example.com",
    MatchWWW: true,
    IncludeSubdomains: true,
}
```

Without the two booleans, only the same hostname matches. Schemes and ports do not affect hostname matching. `MatchWWW` treats `example.com` and `www.example.com` as equivalent in both directions. `IncludeSubdomains` includes `www.example.com` and `blog.example.com` for a base of `example.com`. It strips `www.` from the base before checking subdomains, so `blog.example.com` also matches a base of `www.example.com`. Hostname comparisons are case-insensitive.

## Inline filtering

```go
c.Profile = crawler.ProfileFunc(func(u string) bool {
    return !strings.Contains(u, "/admin")
})
```

## Custom crawl profiles

For reusable filtering logic, implement `Profile`:

```go
type MyProfile struct{}

func (MyProfile) ShouldCrawl(raw string) bool {
    u, err := url.Parse(raw)
    return err == nil && u.Hostname() == "example.com" &&
        !strings.Contains(u.Path, "/private")
}
```

Set `c.Profile = MyProfile{}`. The default is `AllURLs{}`. Profiles run before adding discoveries and again before scheduling resumed URLs. They run on the scheduler and should not block.

## Always crawl and never crawl

```go
c.AlwaysCrawl = []string{"https://cdn.example.com/*"}
c.NeverCrawl = []string{"*/admin/*", "*/tmp/*"}
```

Patterns match the full URL. `*` matches any characters including slashes and `?` matches one character. Unlike PHP's `fnmatch`, bracket character classes and backslash escapes are not supported.

Always-crawl wins over never-crawl, the profile and robots.txt. It does not bypass depth limits, document noindex/nofollow, HTTP(S) validation, timeouts or response limits.

Only crawl sites you trust or are authorized to crawl. Profiles do not check redirect hops, DNS answers or browser subresources. They are not an SSRF boundary. Use network isolation for hostile input. Headers and query defaults apply to every initial request, including external URLs, so restrict scope before adding credentials.
