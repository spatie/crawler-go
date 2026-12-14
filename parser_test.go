package crawler_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	crawler "github.com/spatie/crawler-go"
)

func TestParsers(t *testing.T) {
	p := crawler.LinkParser{ResourceTypes: []crawler.ResourceType{crawler.Image, crawler.Script, crawler.Stylesheet, crawler.OpenGraphImage}}
	got, err := p.ExtractURLs([]byte(`<base href="https://cdn.example.com/assets/"><a href="../page#fragment">Page</a><a href="../page">Duplicate</a><a href="mailto:a@b.com">Mail</a><a href="/hidden" rel="nofollow">No</a><img data-src="lazy.png"><script src="app.js"></script><link rel="stylesheet" href="style.css"><meta property="og:image" content="social.png">`), "https://example.com/dir/page")
	if err != nil {
		t.Fatal(err)
	}
	var urls []string
	for _, u := range got {
		urls = append(urls, u.URL)
	}
	want := []string{"https://cdn.example.com/page", "https://cdn.example.com/assets/lazy.png", "https://cdn.example.com/assets/app.js", "https://cdn.example.com/assets/style.css", "https://cdn.example.com/assets/social.png"}
	if !reflect.DeepEqual(urls, want) {
		t.Fatalf("%v", urls)
	}
	sitemap := crawler.SitemapParser{}
	got, err = sitemap.ExtractURLs([]byte(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><sitemap><loc>https://example.com/one.xml?a=1&amp;b=2</loc></sitemap><image><loc>https://example.com/not-a-page</loc></image><sitemap><loc>ftp://example.com/no</loc></sitemap></sitemapindex>`), "")
	if err != nil || len(got) != 1 || got[0].URL != "https://example.com/one.xml?a=1&b=2" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestLinkParserExclusions(t *testing.T) {
	for _, follow := range []bool{false, true} {
		p := crawler.LinkParser{FollowNofollow: follow, ResourceTypes: []crawler.ResourceType{crawler.Image}}
		got, err := p.ExtractURLs([]byte(`
			<a href="tel:123">Phone</a>
			<a href="mailto:john@example.com">Email</a>
			<a href="javascript:void(0)">Script</a>
			<a href="/tel:123">Phone path</a>
			<a href="https://example.com/contact/tel:123">Nested phone path</a>
			<a href="/tel%3A123">Encoded colon</a>
			<a href="/TEL:123">Uppercase path</a>
			<a href="/query?next=/tel:123">Query</a>
			<a href="/fragment#tel:123">Fragment</a>
			<a href="/upper" rel="NOFOLLOW">Uppercase</a>
			<a href="/mixed" rel="NoFollow">Mixed case</a>
			<a href="/plain">Plain</a>
			<a href="/lower" rel="nofollow">Lowercase</a>
			<a href="/substring" rel="prefixnofollowSuffix">Substring</a>
			<link rel="next" href="/next/tel:123">
			<img src="/tel:asset.png">
		`), "https://example.com/")
		if err != nil {
			t.Fatal(err)
		}
		var urls []string
		for _, u := range got {
			urls = append(urls, u.URL)
		}
		want := []string{
			"https://example.com/tel%3A123", "https://example.com/TEL:123",
			"https://example.com/query?next=/tel:123", "https://example.com/fragment",
			"https://example.com/upper", "https://example.com/mixed", "https://example.com/plain",
		}
		if follow {
			want = append(want, "https://example.com/lower", "https://example.com/substring")
		}
		want = append(want, "https://example.com/tel:asset.png")
		if !reflect.DeepEqual(urls, want) {
			t.Fatalf("FollowNofollow=%t: URLs = %v, want %v", follow, urls, want)
		}
	}
}

func TestQueueURLNormalization(t *testing.T) {
	for _, raw := range []string{"HTTPS://Example.COM:443/path/?#fragment", "https://example.com/path", "https://example.com/path///"} {
		if got := crawler.URLKey(raw); got != "https://example.com/path" {
			t.Fatalf("URLKey(%q)=%q", raw, got)
		}
	}
	for _, raw := range []string{"https://example.com/path?a=1&b=2", "https://example.com:444/path", "http://example.com/path", "https://example.com/Path"} {
		if crawler.URLKey(raw) == "https://example.com/path" {
			t.Fatalf("collapsed distinct URL %q", raw)
		}
	}
	if got := crawler.URLKey("https://example.com/a%2F/"); got != "https://example.com/a%2F" {
		t.Fatalf("encoded slash lost: %q", got)
	}
}

func TestInternalProfile(t *testing.T) {
	for _, tc := range []struct {
		www, sub bool
		url      string
		want     bool
	}{
		{false, false, "https://example.com:8443/page", true},
		{false, false, "https://www.example.com", false},
		{true, false, "https://www.example.com", true},
		{false, true, "https://blog.example.com", true},
		{false, true, "https://www.example.com", true},
		{true, true, "https://evil-example.com", false},
		{true, true, "https://example.com.evil.com", false},
	} {
		p := crawler.InternalURLs{BaseURL: "https://example.com", MatchWWW: tc.www, IncludeSubdomains: tc.sub}
		if got := p.ShouldCrawl(tc.url); got != tc.want {
			t.Fatalf("%+v got %t", tc, got)
		}
	}
	for _, base := range []string{"", "not a url", "https://www."} {
		p := crawler.InternalURLs{BaseURL: base, MatchWWW: true, IncludeSubdomains: true}
		if p.ShouldCrawl("https://evil.com.") {
			t.Fatalf("base %q admitted a host ending in a dot", base)
		}
	}
}

func TestLinkParserBoundsMemory(t *testing.T) {
	base := "https://example.com/" + strings.Repeat("x", 1024*1024) + "/"
	var body strings.Builder
	body.WriteString(`<base href="` + base + `">`)
	for i := range 20 {
		fmt.Fprintf(&body, `<a href="p%d">P</a>`, i)
	}
	urls, err := crawler.LinkParser{}.ExtractURLs([]byte(body.String()), "https://example.com/")
	if err != nil || len(urls) == 0 || len(urls) >= 20 {
		t.Fatalf("extracted %d URLs of 1 MiB each, err %v", len(urls), err)
	}
}

func TestLinkTextExcludesNestedLinks(t *testing.T) {
	nested := `<svg><a href="/outer">outer<a href="/inner">inner</a></a></svg>`
	urls, err := crawler.LinkParser{}.ExtractURLs([]byte(nested), "https://example.com/")
	if err != nil || len(urls) != 2 || urls[0].LinkText != "outer" || urls[1].LinkText != "inner" {
		t.Fatalf("nested links %+v %v", urls, err)
	}
}

func TestCDATAInXMLNeverBecomesLinks(t *testing.T) {
	feed := `<rss><channel><item><link>https://example.com/post</link><description><![CDATA[x > y <a href="https://evil.example/">z</a>]]></description></item></channel></rss>`
	declared := "\xEF\xBB\xBF\n<?xml version=\"1.0\"?>" + feed
	urls, err := crawler.LinkParser{}.ExtractURLs([]byte(declared), "https://example.com/")
	if err != nil || len(urls) != 0 {
		t.Fatalf("declared XML yielded %+v %v", urls, err)
	}
	var found []string
	c := newCrawler(t, "https://example.com/feed", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Client.Transport = crawler.FakeTransport{"https://example.com/feed": {Body: feed, Header: http.Header{"Content-Type": {"application/rss+xml"}}}}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
			doc, err := r.DOM()
			if err != nil {
				t.Fatal(err)
			}
			if doc.Find("a").Length() != 0 {
				t.Error("DOM turned CDATA text into a link")
			}
		}, OnWillCrawl: func(u crawler.CrawlURL) { found = append(found, u.URL) }}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("crawled %v", found)
	}
}
