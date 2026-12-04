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

### Matching www and non-www

By default, `InternalURLs` treats `example.com` and `www.example.com` as different hosts. Set `MatchWWW` to true to treat them as equivalent. This works in both directions.

### Combining MatchWWW and IncludeSubdomains

Both options can be used together. `IncludeSubdomains` strips `www.` before checking subdomains, so `blog.example.com` also matches a base URL of `www.example.com`.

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

Set `c.Profile = MyProfile{}` to use your profile. The built-in `AllURLs` profile crawls all URLs, including external sites, and is the default. Use `InternalURLs` for the same host, with `IncludeSubdomains` for its subdomains.

## Always crawl and never crawl

```go
c.AlwaysCrawl = []string{"https://cdn.example.com/*"}
c.NeverCrawl = []string{"*/admin/*", "*/tmp/*"}
```

`AlwaysCrawl` patterns bypass both the crawl profile and robots.txt rules. This is useful for checking external assets while keeping the crawl scoped to your own site.

`NeverCrawl` patterns block matching URLs from being added to the queue. When a URL matches both lists, `AlwaysCrawl` wins.

Patterns use case-sensitive POSIX `fnmatch` syntax. `*` matches any bytes and `?` matches one byte, including slashes. Bracket lists (`[abc]`), ranges (`[a-z]`), negation (`[!abc]` or `[^abc]`), POSIX classes (`[[:digit:]]`) and backslash escapes are supported. In Go raw strings, write `\*` to match a literal asterisk.

URLs longer than 1024 bytes match neither list, even with a `*` pattern. The crawl profile and robots rules still apply to those URLs. Matching uses C-locale byte semantics. PHP deployments using another locale can differ for unescaped non-ASCII characters.
