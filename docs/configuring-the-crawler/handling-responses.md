---
title: Response filtering
weight: 5
---

## Maximum response size

Most HTML pages are small, but the crawler can pick up large PDFs and media files. The default maximum retained body is 2 MiB. Set `Config.MaxResponseSize = 3 * 1024 * 1024` for 3 MiB.

Bodies are always read incrementally through a bounded reader. There is no streaming switch. At the cap, the crawler closes the HTTP body without waiting for EOF and keeps the prefix, matching the PHP implementation's bounded-read behavior. A prefix can split HTML or UTF-8. Status and headers remain unchanged, and Content-Length may exceed retained bytes. Body read errors before the cap go to `OnFailed`.

This is a per-response retained-byte limit, not a total memory ceiling. Parsed DOMs, queued URLs and concurrent response bodies consume additional memory. Custom renderers own their allocation limits, and their returned HTML is truncated to the same cap.

## Allowed MIME types

```go
c.AllowedMIMETypes = []string{"text/html", "text/plain"}
```

By default, every response body is read up to the cap and parsed for links. An allowlist prevents reading bodies with other Content-Type values. Like PHP, matching is a case-insensitive substring, and a missing Content-Type is allowed.

A disallowed MIME type still produces `OnCrawled` with an empty body when its HTTP status is successful. There is no document robots check or URL extraction for empty bodies. HTTP 4xx/5xx still produce `OnFailed`. MIME filtering does not prevent requests or download headers.
