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

Patterns use case-sensitive POSIX `fnmatch` syntax. `*` matches any sequence and `?` matches one character, including slashes. Bracket lists (`[abc]`), ranges (`[a-z]`), negation (`[!abc]` or `[^abc]`), POSIX classes (`[[:digit:]]`) and backslash escapes are supported. In Go raw strings, write `\*` to match a literal asterisk.

UTF-8 matching follows PHP on glibc 2.41 with the `C.UTF-8` locale. A failed character match retries as bytes, so both `?` and `??` match `é`. Literal Unicode, bracket lists such as `[é中]`, negation and escapes match whole Unicode code points in the character pass. Combining sequences are not normalized. Invalid UTF-8 uses byte matching only.

POSIX classes follow the reference's Unicode rules. For example, `[[:alpha:]]` matches `é`, `中` and the Arabic digit `١`, but `[[:digit:]]` matches only ASCII digits. `[[:punct:]]` also includes symbols such as emoji. Ranges retain the reference's restricted collation behavior. `[é-ë]` matches `ê`, but `[α-ω]` does not match `β`.

Patterns, robots rules and your crawl profile see each URL in a normalized form, the way it is requested: the scheme and host in lower case, without user info, a fragment, a default port or dot segments, with a decimal IPv4 host written as dotted quad, an empty path written as `/`, and with percent-encoded letters, digits and `-._~` decoded. So `http://STATUS.example.com:80/%61dmin` is matched as `http://status.example.com/admin`. Other characters keep their spelling. Your observers still receive the URL as it was found.

URLs longer than 1024 bytes cannot be matched against patterns, even with a `*` pattern. This is a byte limit, not a character limit. Such a URL never matches an `AlwaysCrawl` pattern, and it is not crawled when any `NeverCrawl` pattern is configured. Otherwise the crawl profile and robots rules still apply to those URLs.

The matcher does not depend on the Go process's locale. Exact behavior across libc implementations or locales is not guaranteed. POSIX class membership uses Go's bundled Unicode tables, so newly assigned or reclassified characters can differ from PHP's libc tables. Malformed bracket patterns are best-effort compatible, with a known difference for unterminated negated ranges ending in `-`. See [PARITY.md](https://github.com/spatie/crawler-go/blob/main/PARITY.md#pattern-matching-reference-and-limitations) for the reference and limitations.
