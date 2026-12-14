# Go crawler behavior reference

PHP [spatie/crawler](https://github.com/spatie/crawler) v9 defines this port's behavior. [spatie/rust-crawler](https://github.com/spatie/rust-crawler) supplied lessons about cancellation, bounded reads, checkpoint delivery and concurrency budgets. Rust-only Markdown extraction, SQLite storage, CLI commands, mapping and its private-network policy are not PHP parity requirements and are not included.

## Behavior and customization

| PHP responsibility | Go contract |
| --- | --- |
| Create, configure, start | `New(url, ...func(*Config))`, `Start(ctx)` |
| Crawl profiles and closures | `Profile`, `ProfileFunc`, `AllURLs`, `InternalURLs` |
| Observer classes and callbacks | `Observer`, `Callbacks`, serial notification |
| URL collection | `FoundURLs(ctx)` with status and first-discovery metadata |
| Custom queue and serialized resume | `Queue`, `MemoryQueue` JSON checkpoints |
| URL normalization | `URLKey` preserves PHP trailing-slash deduplication |
| Custom parser | `Parser`, `ParserFunc`, `LinkParser`, `SitemapParser` |
| Resource discovery | Links, images, scripts, stylesheets and Open Graph images |
| Request client options and middleware | `*http.Client`, `http.Transport`, `http.RoundTripper` |
| Credentials for the crawled site only, `sendCredentialsToHosts` | `Headers`, `QueryParameters`, `CredentialHosts` |
| Fulfilled and failed handler subclasses | `FulfilledHandler`, `FailedHandler`, optional `next` |
| JavaScript renderer interface | `Renderer`, `RendererFunc`, `FinalURLRenderer`, `CloudflareRenderer` |
| Fixed and adaptive throttles | `Throttle`, `FixedDelayThrottle`, `AdaptiveThrottle` |
| Robots.txt and document robots | Released `robots-txt-go` parsers |
| Limits and progress | Cumulative and execution limits, reserved attempt slots, `Progress` |
| Signals and stop callback | Application-owned contexts, `ShouldStop` |
| Response DOM | On-demand goquery document |
| Transfer timing | Measured `httptrace` phases with nil for unavailable values |
| Fake responses | `FakeTransport`, missing URLs return 404 without network I/O |

Replacement tests exercise a real custom profile, queue type, parser, renderer, fulfilled handler and failed handler through `Start`. HTTP fixture tests cover cookies, headers, robots identity, retries, redirects, MIME filtering and bounded bodies. Cancellation tests assert pending queue recovery. Limits and JSON tests cover concurrent reservation and resume.

## Deliberate Go differences

- Configuration uses typed fields and standard clients, not fluent PHP method names or an untyped option map. Durations use `time.Duration`.
- New validates positive concurrency, nonnegative body size, delays and retries, and HTTP(S) seeds without embedded credentials.
- A negative count, depth or duration limit is unlimited. Zero is a real limit. Configure defaults through `New`, not a zero `Config` literal.
- External URLs remain in scope by default, matching PHP. No SSRF firewall is claimed. Use network isolation and restrictive profiles for untrusted input.
- Robots.txt is read per scheduled origin, not only for the seed. Fetch errors fail open as PHP does, except cancellation. Robots bodies have a 500 KiB read cap, and the line crossing it is ignored. Generic document robots directives use the robots package's default identity.
- Always/never patterns use case-sensitive POSIX `fnmatch` syntax, including slash-crossing wildcards, bracket classes, ranges, negation and backslash escapes. URLs longer than 1024 bytes never match `AlwaysCrawl` and are excluded whenever `NeverCrawl` has patterns. Matching targets PHP's `C.UTF-8` behavior on glibc 2.41 rather than following the host process's locale. See the reference and limitations below.
- No process-wide signal handlers are installed. Cancellation cancels HTTP work and releases unfinished claims. `ShouldStop` drains in-flight work instead.
- Count slots are reserved before workers start. Results already in flight still receive callbacks after reaching the scheduling cap. Cumulative counts use the queue's processed count, including policy skips on resume. Cancelled requests can run again.
- Queue JSON is a snapshot, not crash-safe storage or exactly-once result delivery. Reapply configuration and keep a queue tied to its seed in application storage. No SQLite dependency is added.
- The response body always uses a bounded reader and retains the prefix, as the PHP source does. There is no separate streaming toggle. Read errors are failures rather than silently ignored partial reads.
- HTTP 4xx/5xx consistently use failed callbacks, including fakes. Failed URL collection retains its original depth. Network failures have status 0.
- Credentials are `Headers` (apart from `User-Agent`) and `QueryParameters`. They go to the start URL's host, to the hosts that an `InternalURLs` profile admits with `MatchWWW` and `IncludeSubdomains`, and to `CredentialHosts`, on every redirect hop and robots.txt request, never over `http` on an `https` crawl. There is no `cookies()` option: applications seed the jar and mark cookies of an `https` site `Secure` themselves.
- The default Go client has a five-hop redirect cap. Go's cookie, proxy and sensitive-header redirect rules apply. Every redirect hop must pass the always/never patterns and the profile, otherwise the redirecting URL fails. Policies do not cover browser subresources.
- Renderers are explicitly supplied. The core does not automatically install or run Browsershot. Applications can adapt their selected browser package without making HTTP-only users depend on it. Rendered HTML supplies document robots and extraction, while initial HTTP status, URL and statistics remain unchanged. A `FinalURLRenderer`, PHP's `ReportsFinalUrl`, returns the final URL with the body instead of keeping it as renderer state, because renderers run concurrently. That URL must be in the crawl scope and becomes `FinalURL`.
- Handler errors are returned by `Start`. Per-request HTTP, network, rendering and parser errors go to observers, as in PHP. A page whose links cannot be extracted fails instead of being crawled. Backend errors are never silently discarded.
- DOM parsing is on demand and not cached by the response. Bytes are not charset-transcoded. Exact request-wire size and redirect-phase duration are unavailable, not fabricated.

The docs retain the PHP hierarchy and task headings. See each page for the specific contracts and examples. Go modules release through immutable Git tags, starting with v0.1.0 and then consecutive patches only.

## Pattern matching reference and limitations

The reference is PHP 8.4.28 with glibc 2.41 and `LC_ALL=C.UTF-8`. Valid UTF-8 patterns and URLs first match as Unicode code points. If that fails, the matcher retries as bytes, matching [glibc's fallback](https://github.com/bminor/glibc/blob/glibc-2.41/posix/fnmatch.c). Both `?` and `??` therefore match `é`. Invalid UTF-8 goes straight to byte matching. Matching does not normalize Unicode or percent-decode URLs.

Bracket lists, negation, escapes and single-character collating/equivalence symbols accept Unicode characters. Range matching retains the reference's restricted wide-character collation table, which has entries only through U+00FF. `[é-ë]` matches `ê`, but `[α-ω]` does not match `β`. When the upper bound has no collation entry, only an exact lower-bound match can succeed in the character pass. The byte fallback still applies. This follows [glibc's range handling](https://github.com/bminor/glibc/blob/glibc-2.41/posix/fnmatch_loop.c), not arbitrary locale collation.

POSIX `alpha` includes Unicode letters, letter numbers, alphabetic marks and non-ASCII decimal digits. `digit` and `xdigit` remain ASCII-only. `lower` and `upper` include the corresponding Unicode properties and case mappings. `punct` includes printable non-alphanumeric symbols, not just Unicode punctuation. Non-breaking spaces are not `space` or `blank`, while line and paragraph separators are both `space` and `cntrl`.

Class membership uses Go's bundled Unicode tables, currently Unicode 17.0.0, rather than a frozen copy of libc's tables. Characters assigned or reclassified between those versions can differ. For example, U+088F is `alpha` in this Go version but not in the reference, and U+0295 is no longer `lower` in Go but remains `lower` in the reference. Exact Unicode-version parity, other locales, other libc implementations and multi-character collation are not claimed. Malformed bracket expressions are best-effort compatible. Unterminated negated ranges ending in `-` have a remaining PHP/glibc edge-case difference.
