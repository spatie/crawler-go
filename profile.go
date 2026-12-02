package crawler

import (
	"net/url"
	"regexp"
	"strings"
)

type AllURLs struct{}

func (AllURLs) ShouldCrawl(string) bool { return true }

type InternalURLs struct {
	BaseURL           string
	MatchWWW          bool
	IncludeSubdomains bool
}

func (p InternalURLs) ShouldCrawl(raw string) bool {
	b, e := url.Parse(p.BaseURL)
	if e != nil {
		return false
	}
	u, e := url.Parse(raw)
	if e != nil {
		return false
	}
	base, host := strings.ToLower(b.Hostname()), strings.ToLower(u.Hostname())
	if host == base {
		return true
	}
	if p.MatchWWW || p.IncludeSubdomains {
		base, host = strings.TrimPrefix(base, "www."), strings.TrimPrefix(host, "www.")
		if p.MatchWWW && base == host {
			return true
		}
		return p.IncludeSubdomains && strings.HasSuffix(host, "."+base)
	}
	return false
}

// glob uses shell-style wildcards over the entire URL, including slashes.
func glob(pattern, value string) bool {
	var b strings.Builder
	b.WriteString("^")
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteByte('.')
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String()).MatchString(value)
}

func matches(patterns []string, u string) bool {
	for _, p := range patterns {
		if glob(p, u) {
			return true
		}
	}
	return false
}
