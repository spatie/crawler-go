# Crawl all links found on a website using Go

[![Latest version](https://img.shields.io/github/v/release/spatie/crawler-go?style=flat-square)](https://github.com/spatie/crawler-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/crawler-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/crawler-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/crawler-go.svg)](https://pkg.go.dev/github.com/spatie/crawler-go)

Crawl websites concurrently, collect URLs and process responses with callbacks or observers. Customize scope, queues, link extraction, rendering and request handling.

## Support us

[<img src="https://spatie.be/github-ad-image/crawler-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/crawler-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer.

```sh
go get github.com/spatie/crawler-go@v0.1.2
```

## Usage

```go
import (
    "context"
    "fmt"

    "github.com/spatie/crawler-go"
)

func crawl(ctx context.Context) error {
    _, err := crawler.Crawl(ctx, "https://example.com", func(c *crawler.Config) {
        c.Profile = crawler.InternalURLs{BaseURL: "https://example.com"}
        c.MaxDepth = 3
        c.Observers = []crawler.Observer{crawler.Callbacks{
            OnCrawled: func(r *crawler.Response, p crawler.Progress) {
                fmt.Printf("%s: %d\n", r.URL, r.Status)
            },
        }}
    })
    return err
}
```

`Crawl` accepts the same configuration callbacks as `New` and returns the finish reason and error from `Start`. Use `New` when you need a reusable crawler, a resumable queue or `c.FoundURLs(ctx)` to collect successful and failed URLs, including their status, parent URL, depth and resource type. See the [documentation](https://spatie.be/docs/crawler-go/v1/introduction) and [Go port behavior notes](PARITY.md).

Requests preserve the original query encoding and order unless you configure `QueryParameters`. `InternalURLs.IncludeSubdomains` includes `www` as well as other subdomains.

Only crawl sites you trust or are authorized to crawl. By default, external links are in scope, just like the PHP package. This is not an SSRF firewall. Use a restrictive profile and network isolation for untrusted URLs. Review credential exposure before setting headers on a crawl that can leave your site.

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/crawler-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
