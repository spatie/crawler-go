package crawler_test

import (
	"strings"
	"testing"

	crawler "github.com/spatie/crawler-go"
)

func TestCrawlPatterns(t *testing.T) {
	for _, tc := range []struct {
		name, pattern, suffix string
		match                 bool
	}{
		{"star crosses slashes", "*/a*d", "a/b/c/d", true},
		{"question crosses slash", "*/a?b", "a/b", true},
		{"case sensitive", "*/UPPER", "upper", false},
		{"bracket list", "*/[abc]", "b", true},
		{"range", "*/[a-z][0-9]", "m5", true},
		{"negation", "*/[!a-c]", "z", true},
		{"negation rejects", "*/[!a-c]", "b", false},
		{"caret negation", "*/[^a-c]", "z", true},
		{"class crosses slash", "*/a[/]b", "a/b", true},
		{"named class", "*/[[:digit:]][[:upper:]]", "5A", true},
		{"named class rejects", "*/[[:digit:]]", "a", false},
		{"unknown class", "*/[[:bogus:]]", "b", false},
		{"matched before unknown class", "*/[a[:bogus:]]", "a", true},
		{"collating symbol", "*/[[.a.]]", "a", true},
		{"equivalence class", "*/[[=a=]]", "a", true},
		{"collating range", "*/[[.a.]-[.z.]]", "m", true},
		{"collating trailing hyphen", "*/[[.a.]-]", "-", true},
		{"collating trailing hyphen excludes symbol", "*/[[.a.]-]", "a", false},
		{"literal closing bracket", "*/[]a]", "]", true},
		{"literal hyphen", "*/[-a]", "-", true},
		{"trailing hyphen", "*/[a-]", "-", true},
		{"reversed range", "*/[z-a]", "z", false},
		{"escaped star", `*/\*`, "*", true},
		{"escaped star rejects", `*/\*`, "other", false},
		{"escaped question", `*/\?`, "?", true},
		{"escaped bracket", `*/\[x]`, "[x]", true},
		{"escaped range delimiter", `*/[a\-c]`, "-", true},
		{"escaped closing bracket", `*/[a\]]`, "]", true},
		{"trailing escape", "*/a\\", "a\\", false},
		{"unclosed bracket", "*/[abc", "[abc", true},
		{"empty bracket", "*/[]", "[]", true},
		{"empty negated bracket", "*/[!]", "[!]", true},
		{"byte wildcard", "*/??", "é", true},
		{"one byte wildcard", "*/?", "é", false},
		{"byte wildcard rejects extra byte", "*/???", "é", false},
		{"literal unicode", "*/é", "é", true},
		{"1024 bytes", "*", strings.Repeat("x", 1024-len("https://example.com/")), true},
		{"1025 bytes", "*", strings.Repeat("x", 1025-len("https://example.com/")), false},
		{"1024 multibyte bytes", "*", strings.Repeat("é", (1024-len("https://example.com/"))/2), true},
		{"1025 multibyte bytes", "*", "x" + strings.Repeat("é", (1025-len("https://example.com/")-1)/2), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, always := range []bool{true, false} {
				name := "never"
				if always {
					name = "always"
				}
				t.Run(name, func(t *testing.T) {
					const seed = "https://seed.example.com/"
					target := "https://example.com/" + tc.suffix
					var admitted bool
					c := newCrawler(t, seed, func(c *crawler.Config) {
						c.IgnoreRobots = true
						c.Concurrency = 1
						c.Profile = crawler.ProfileFunc(func(u string) bool { return u == seed || !always })
						c.AlwaysCrawl = []string{seed}
						if always {
							c.AlwaysCrawl = append(c.AlwaysCrawl, tc.pattern)
							c.NeverCrawl = []string{tc.pattern}
						} else {
							c.NeverCrawl = []string{tc.pattern}
						}
						c.Client.Transport = crawler.FakeTransport{seed: {Body: "seed"}}
						c.Parser = crawler.ParserFunc(func(_ []byte, u string) ([]crawler.ExtractedURL, error) {
							if u == seed {
								return []crawler.ExtractedURL{{URL: target}}, nil
							}
							return nil, nil
						})
						c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
							if r.URL == target {
								admitted = true
							}
						}, OnFailed: func(f crawler.Failure, _ crawler.Progress) {
							if f.URL == target {
								admitted = true
							}
						}}}
					})
					if _, err := c.Start(t.Context()); err != nil {
						t.Fatal(err)
					}
					want := tc.match
					if !always {
						want = !tc.match
					}
					if admitted != want {
						t.Fatalf("pattern %q, URL %q: admitted = %t, want %t", tc.pattern, target, admitted, want)
					}
				})
			}
		})
	}
}

func TestAlwaysCrawlOverridesProfileNeverAndRobots(t *testing.T) {
	const seed = "https://example.com/"
	const target = seed + "b*"
	var crawled []string
	c := newCrawler(t, seed, func(c *crawler.Config) {
		c.Concurrency = 1
		c.Profile = crawler.ProfileFunc(func(string) bool { return false })
		c.AlwaysCrawl = []string{seed, `*/[a-c]\*`}
		c.NeverCrawl = []string{"*"}
		c.Client.Transport = crawler.FakeTransport{
			seed:                {Body: `<a href="/b*">Forced</a>`},
			target:              {Body: "target"},
			seed + "robots.txt": {Body: "User-agent: *\nDisallow: /"},
		}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
			crawled = append(crawled, r.URL)
		}}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(crawled) != 2 {
		t.Fatalf("crawled = %v, want seed and forced URL", crawled)
	}
	if crawled[1] != target {
		t.Fatalf("crawled = %v, want forced URL %q", crawled, target)
	}
}
