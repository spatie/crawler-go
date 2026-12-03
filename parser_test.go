package crawler_test

import (
	"reflect"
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
}
