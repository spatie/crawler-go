package crawler_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	crawler "github.com/spatie/crawler-go"
)

// recordingTransport serves fakes and records every request that reaches the network.
type recordingTransport struct {
	fakes    crawler.FakeTransport
	mu       sync.Mutex
	requests []*http.Request
}

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.requests = append(r.requests, req.Clone(context.Background()))
	r.mu.Unlock()
	return r.fakes.RoundTrip(req)
}

func (r *recordingTransport) requestsTo(host string) []*http.Request {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*http.Request
	for _, req := range r.requests {
		if req.URL.Hostname() == host {
			out = append(out, req)
		}
	}
	return out
}

func redirectTo(location string) crawler.FakeResponse {
	return crawler.FakeResponse{Status: http.StatusFound, Header: http.Header{"Location": {location}}}
}

func TestRedirectsStayInCrawlScope(t *testing.T) {
	for _, tc := range []struct {
		name      string
		configure func(*crawler.Config)
		location  string
	}{
		{"profile", func(c *crawler.Config) { c.Profile = crawler.InternalURLs{BaseURL: "https://EXAMPLE.com"} }, "https://other.example/secret"},
		{"never crawl", func(c *crawler.Config) { c.NeverCrawl = []string{"*/admin*"} }, "https://example.com/admin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &recordingTransport{fakes: crawler.FakeTransport{
				"https://example.com/":       {Body: `<a href="/moved">Moved</a><a href="/inside">Inside</a>`},
				"https://example.com/moved":  redirectTo(tc.location),
				"https://example.com/inside": redirectTo("https://example.com/page"),
				"https://example.com/page":   {Body: "Page"},
			}}
			var failed []crawler.Failure
			var crawled []string
			c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
				c.IgnoreRobots = true
				c.Client.Transport = transport
				c.Headers.Set("X-Api-Key", "secret")
				tc.configure(c)
				c.Observers = []crawler.Observer{crawler.Callbacks{
					OnFailed:  func(f crawler.Failure, _ crawler.Progress) { failed = append(failed, f) },
					OnCrawled: func(r *crawler.Response, _ crawler.Progress) { crawled = append(crawled, r.FinalURL) },
				}}
			})
			if _, err := c.Start(t.Context()); err != nil {
				t.Fatal(err)
			}
			for _, req := range transport.requests {
				if req.URL.String() == tc.location {
					t.Fatalf("followed a redirect out of scope to %s", req.URL)
				}
			}
			if len(failed) != 1 || failed[0].URL != "https://example.com/moved" || !strings.Contains(failed[0].Err.Error(), "crawl scope") {
				t.Fatalf("failures %+v", failed)
			}
			if !strings.Contains(strings.Join(crawled, " "), "https://example.com/page") {
				t.Fatalf("in-scope redirect not followed: %v", crawled)
			}
		})
	}
}

func TestScopeChecksSeeTheNormalizedURL(t *testing.T) {
	transport := &recordingTransport{fakes: crawler.FakeTransport{
		"https://example.com/": {Body: `<a href="https://EXAMPLE.com:443/%61dmin">A</a><a href="https://example.com/x/%2E%2E/admin/">B</a><a href="/public">Public</a>`},
	}}
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Client.Transport = transport
		c.NeverCrawl = []string{"https://example.com/admin*"}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, req := range transport.requests {
		paths = append(paths, req.URL.Path)
	}
	if strings.Join(paths, " ") != "/ /public" {
		t.Fatalf("requested %v, want only the start URL and /public", paths)
	}
}

func TestCredentialsOnlyGoToTheCrawledSite(t *testing.T) {
	transport := &recordingTransport{fakes: crawler.FakeTransport{
		"https://example.com/?key=secret": {Body: `<a href="https://other.example/">Other</a><a href="http://example.com/plain">Plain</a>` +
			`<a href="/moved">Moved</a><a href="https://www.example.com/">WWW</a><a href="https://api.example/">API</a><a href="/page">Page</a>`},
		"https://example.com/moved?key=secret": redirectTo("https://redirect.example/"),
	}}
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.Client.Transport = transport
		c.Profile = crawler.InternalURLs{BaseURL: "https://example.com", MatchWWW: true}
		c.AlwaysCrawl = []string{"https://other.example/*", "http://example.com/*", "https://redirect.example/*", "https://api.example/*"}
		c.CredentialHosts = []string{"API.example"}
		c.Headers.Set("Authorization", "Bearer secret")
		c.Headers.Set("User-Agent", "bot")
		c.QueryParameters.Set("key", "secret")
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"example.com": true, "www.example.com": true, "api.example": true, "other.example": false, "redirect.example": false}
	for host, credentials := range want {
		requests := transport.requestsTo(host)
		if len(requests) == 0 {
			t.Fatalf("no request to %s", host)
		}
		for _, req := range requests {
			plain := req.URL.Scheme == "http"
			got := req.Header.Get("Authorization") == "Bearer secret" && req.URL.Query().Get("key") == "secret"
			leaked := req.Header.Get("Authorization") != "" || req.URL.Query().Has("key")
			if req.Header.Get("User-Agent") != "bot" {
				t.Fatalf("%s lacks the user agent", req.URL)
			}
			if credentials && !plain && !got {
				t.Fatalf("%s lacks credentials: %v", req.URL, req.Header)
			}
			if (!credentials || plain) && leaked {
				t.Fatalf("%s received credentials: %v", req.URL, req.Header)
			}
		}
	}
}

func TestCookieJarRefusesPublicSuffixes(t *testing.T) {
	transport := &recordingTransport{fakes: crawler.FakeTransport{
		"https://evil.co.uk/": {
			Body:   `<a href="https://victim.co.uk/">Victim</a>`,
			Header: http.Header{"Set-Cookie": {"planted=1; Domain=co.uk; Path=/", "own=1; Domain=evil.co.uk; Path=/"}},
		},
		"https://victim.co.uk/": {Body: `<a href="https://evil.co.uk/page">Back</a>`},
	}}
	c := newCrawler(t, "https://evil.co.uk", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Concurrency = 1
		c.Client.Transport = transport
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, req := range transport.requestsTo("victim.co.uk") {
		if _, err := req.Cookie("planted"); err == nil {
			t.Fatalf("cookie for public suffix sent to %s", req.URL)
		}
	}
	for _, req := range transport.requestsTo("evil.co.uk") {
		if req.URL.Path == "/page" {
			if _, err := req.Cookie("own"); err != nil {
				t.Fatal("a site's own cookie was not kept")
			}
		}
	}
}

func TestURLsLongerThan8192BytesAreNotRequested(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("x", 8192)
	transport := &recordingTransport{fakes: crawler.FakeTransport{
		"https://example.com/":      {Body: `<a href="` + long + `">Long</a><a href="/moved">Moved</a>`},
		"https://example.com/moved": redirectTo(long + "y"),
	}}
	var failed []string
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Client.Transport = transport
		c.Observers = []crawler.Observer{crawler.Callbacks{OnFailed: func(f crawler.Failure, _ crawler.Progress) { failed = append(failed, f.URL) }}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, req := range transport.requests {
		if len(req.URL.String()) > 8192 {
			t.Fatalf("requested a URL of %d bytes", len(req.URL.String()))
		}
	}
	if strings.Join(failed, " ") != "https://example.com/moved" {
		t.Fatalf("failures %v", failed)
	}
}

func TestCookieJarIsLimited(t *testing.T) {
	var setCookies []string
	for i := range 100 {
		setCookies = append(setCookies, fmt.Sprintf("c%d=1; Path=/", i))
	}
	transport := &recordingTransport{fakes: crawler.FakeTransport{
		"https://example.com/":    {Body: `<a href="/one">One</a>`, Header: http.Header{"Set-Cookie": setCookies}},
		"https://example.com/one": {Body: `<a href="/two">Two</a>`, Header: http.Header{"Set-Cookie": {"huge=" + strings.Repeat("x", 5000)}}},
	}}
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Concurrency = 1
		c.Client.Transport = transport
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	last := transport.requests[len(transport.requests)-1]
	if last.URL.Path != "/two" {
		t.Fatalf("last request %s", last.URL)
	}
	if n := len(last.Cookies()); n != 50 {
		t.Fatalf("sent %d cookies, want the first 50", n)
	}
	if _, err := last.Cookie("huge"); err == nil {
		t.Fatal("kept a cookie larger than 4096 bytes")
	}
}
