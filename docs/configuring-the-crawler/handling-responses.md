---
title: Response filtering
weight: 5
---

## Maximum response size

Most HTML pages are small, but the crawler could accidentally pick up large files such as PDFs and MP3s. To keep memory usage low, it reads at most 2 MiB from each response. Larger bodies are truncated.

You can change this with `Config.MaxResponseSize`. For example, `3 * 1024 * 1024` allows 3 MiB.

## Allowed MIME types

```go
c.AllowedMIMETypes = []string{"text/html", "text/plain"}
```

By default, every found page is downloaded up to the maximum response size and parsed for links. Set `AllowedMIMETypes` to prevent reading bodies with other content types. This mostly saves bandwidth.

Successful responses with a non-allowed MIME type still notify your observers through `OnCrawled`, with an empty body. Robots checking and URL extraction are skipped because there is no HTML to parse.
