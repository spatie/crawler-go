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
| Fulfilled and failed handler subclasses | `FulfilledHandler`, `FailedHandler`, optional `next` |
| JavaScript renderer interface | `Renderer`, `RendererFunc`, `CloudflareRenderer` |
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
- Robots.txt is read per scheduled origin, not only for the seed. Fetch errors fail open as PHP does, except cancellation. Robots bodies have a 2 MiB read cap. Generic document robots directives use the robots package's default identity.
- Always/never patterns use case-sensitive POSIX `fnmatch` syntax, including slash-crossing wildcards, bracket classes, ranges, negation and backslash escapes. URLs longer than 1024 bytes match neither list. Matching uses C-locale byte semantics rather than PHP's process-dependent locale.
- No process-wide signal handlers are installed. Cancellation cancels HTTP work and releases unfinished claims. `ShouldStop` drains in-flight work instead.
- Count slots are reserved before workers start. Results already in flight still receive callbacks after reaching the scheduling cap. Cumulative counts use the queue's processed count, including policy skips on resume. Cancelled requests can run again.
- Queue JSON is a snapshot, not crash-safe storage or exactly-once result delivery. Reapply configuration and keep a queue tied to its seed in application storage. No SQLite dependency is added.
- The response body always uses a bounded reader and retains the prefix, as the PHP source does. There is no separate streaming toggle. Read errors are failures rather than silently ignored partial reads.
- HTTP 4xx/5xx consistently use failed callbacks, including fakes. Failed URL collection retains its original depth. Network failures have status 0.
- The default Go client has a five-hop redirect cap. Go's cookie, proxy and sensitive-header redirect rules apply. Policies do not cover redirect hops or browser subresources.
- Renderers are explicitly supplied. The core does not automatically install or run Browsershot. Applications can adapt their selected browser package without making HTTP-only users depend on it. Rendered HTML supplies document robots and extraction, while initial HTTP status, URL and statistics remain unchanged.
- Parser and handler errors are returned by `Start`. Per-request HTTP, network and rendering errors go to observers. Backend errors are never silently discarded.
- DOM parsing is on demand and not cached by the response. Bytes are not charset-transcoded. Exact request-wire size and redirect-phase duration are unavailable, not fabricated.

The docs retain the PHP hierarchy and task headings. See each page for the specific contracts and examples. Go modules release through immutable Git tags, starting with v0.1.0 and then consecutive patches only.
