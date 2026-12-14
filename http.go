package crawler

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
)

// NewHTTPClient returns an independent client with cookies that respect the
// public suffix list, verified TLS,
// a 10-second connection/request timeout and at most five redirect hops.
// Customize its Transport for proxies, TLS, connection settings and middleware.
func NewHTTPClient() *http.Client {
	// Without a public suffix list the jar accepts Domain=co.uk, and every
	// host of a crawl shares it, so one site could plant cookies for others.
	inner, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	jar := &limitedJar{jar: inner, keys: make(map[string]map[string]bool)}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	return &http.Client{Transport: t, Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(_ *http.Request, via []*http.Request) error {
		if len(via) > 5 {
			return &redirectError{}
		}
		return nil
	}}
}

// Every host of a crawl shares one cookie jar that is kept until the crawl
// ends. These RFC 6265 section 6.1 limits keep a site from filling it up.
const (
	maxCookies            = 3000
	maxCookiesPerDomain   = 50
	maxCookiesPerResponse = 50
	maxCookieLength       = 4096
)

type limitedJar struct {
	jar   http.CookieJar
	mu    sync.Mutex
	keys  map[string]map[string]bool
	total int
}

func (j *limitedJar) Cookies(u *url.URL) []*http.Cookie { return j.jar.Cookies(u) }

func (j *limitedJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	if len(cookies) > maxCookiesPerResponse {
		cookies = cookies[:maxCookiesPerResponse]
	}
	host := strings.ToLower(u.Hostname())
	j.mu.Lock()
	defer j.mu.Unlock()
	kept := make([]*http.Cookie, 0, len(cookies))
	for _, cookie := range cookies {
		if len(cookie.String()) > maxCookieLength {
			continue
		}
		domain := strings.ToLower(strings.TrimPrefix(cookie.Domain, "."))
		if domain == "" {
			domain = host
		}
		// The jar refuses these anyway. They must not take room from others.
		if domain != host && (!strings.HasSuffix(host, "."+domain) || publicsuffix.List.PublicSuffix(domain) == domain) {
			continue
		}
		key := cookie.Name + "\x00" + cookie.Path
		stored := j.keys[domain]
		if cookie.MaxAge < 0 || (!cookie.Expires.IsZero() && cookie.Expires.Before(time.Now())) {
			if stored[key] {
				delete(stored, key)
				j.total--
			}
		} else if !stored[key] {
			if len(stored) >= maxCookiesPerDomain || j.total >= maxCookies {
				continue
			}
			if stored == nil {
				stored = make(map[string]bool)
				j.keys[domain] = stored
			}
			stored[key] = true
			j.total++
		}
		kept = append(kept, cookie)
	}
	j.jar.SetCookies(u, kept)
}

type redirectError struct{}

func (*redirectError) Error() string { return "stopped after 5 redirects" }

func (c *Crawler) fetch(ctx context.Context, u CrawlURL) (*Response, error) {
	var r *Response
	var err error
	for attempt := 0; attempt <= c.config.Retries; attempt++ {
		if attempt > 0 {
			if e := wait(ctx, time.Duration(attempt)*c.config.RetryDelay); e != nil {
				return r, e
			}
		}
		r, err = c.request(ctx, u)
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if err == nil && r.Status < 500 {
			break
		}
	}
	if err != nil {
		return r, err
	}
	if r.Status >= 400 {
		return r, &HTTPError{r}
	}
	// A redirect that reaches this point was deliberately not followed. A
	// browser would follow it anyway, also to a URL outside the crawl scope.
	if c.config.Renderer != nil && len(r.Body) > 0 && !r.IsRedirect() {
		var final string
		if renderer, ok := c.config.Renderer.(FinalURLRenderer); ok {
			r.Body, final, err = renderer.RenderFinalURL(ctx, u.URL)
		} else {
			r.Body, err = c.config.Renderer.Render(ctx, u.URL)
		}
		r.rendered = true
		if err != nil {
			return r, err
		}
		if final != "" {
			// The renderer loads the URL on its own, so a redirect or a script can
			// take it to a page the crawler would not have requested. Such a page
			// is held to the same scope as a redirect the crawler follows.
			f, e := url.Parse(final)
			if e != nil || (f.Scheme != "http" && f.Scheme != "https") || f.Hostname() == "" {
				return r, fmt.Errorf("rendering ended at an invalid URL %q", final)
			}
			f.Fragment, f.RawFragment = "", ""
			if !c.inScope(f.String()) {
				return r, fmt.Errorf("rendering ended outside of the crawl scope at %s", f)
			}
			r.FinalURL = f.String()
		}
		if int64(len(r.Body)) > c.config.MaxResponseSize {
			r.Body = r.Body[:c.config.MaxResponseSize]
		}
	}
	return r, nil
}

func (c *Crawler) request(ctx context.Context, u CrawlURL) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.URL, nil)
	if err != nil {
		return nil, err
	}
	// A user agent is no secret, so every host receives it. The other headers
	// and query parameters are added per hop by credentialTransport.
	req.Header = http.Header{"User-Agent": {c.userAgent()}}
	started := time.Now()
	stats := TransferStatistics{}
	var mu sync.Mutex
	var dnsStart, connectStart, tlsStart time.Time
	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) { mu.Lock(); defer mu.Unlock(); dnsStart = time.Now() },
		DNSDone: func(httptrace.DNSDoneInfo) {
			mu.Lock()
			defer mu.Unlock()
			if !dnsStart.IsZero() {
				d := time.Since(dnsStart)
				stats.DNSLookup = &d
			}
		},
		ConnectStart: func(_, _ string) { mu.Lock(); defer mu.Unlock(); connectStart = time.Now() },
		ConnectDone: func(_, _ string, _ error) {
			mu.Lock()
			defer mu.Unlock()
			if !connectStart.IsZero() {
				d := time.Since(connectStart)
				stats.Connect = &d
			}
		},
		TLSHandshakeStart: func() { mu.Lock(); defer mu.Unlock(); tlsStart = time.Now() },
		TLSHandshakeDone: func(tls.ConnectionState, error) {
			mu.Lock()
			defer mu.Unlock()
			if !tlsStart.IsZero() {
				d := time.Since(tlsStart)
				stats.TLSHandshake = &d
			}
		},
		GotConn: func(i httptrace.GotConnInfo) {
			mu.Lock()
			defer mu.Unlock()
			stats.RemoteAddr = i.Conn.RemoteAddr().String()
		},
		GotFirstResponseByte: func() { mu.Lock(); defer mu.Unlock(); d := time.Since(started); stats.TimeToFirstByte = &d },
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	client := *c.config.Client
	client.Transport = credentialTransport{client.Transport, c}
	var redirects []string
	check := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if check != nil {
			if err := check(req, via); err != nil {
				return err
			}
		} else if len(via) >= 10 {
			return &redirectError{}
		}
		if len(req.URL.String()) > maxURLLength {
			return fmt.Errorf("redirect was not followed because its URL is longer than %d bytes", maxURLLength)
		}
		target := *req.URL
		target.Fragment, target.RawFragment = "", ""
		if !c.inScope(target.String()) {
			return fmt.Errorf("redirect to %s is not allowed by the crawl scope", target.String())
		}
		redirects = append(redirects, req.URL.String())
		return nil
	}
	res, err := client.Do(req)
	if err != nil {
		mu.Lock()
		stats.Duration = time.Since(started)
		measured := stats
		mu.Unlock()
		return nil, &RequestError{Err: err, Statistics: measured}
	}
	defer res.Body.Close()
	r := &Response{CrawlURL: u, Status: res.StatusCode, Header: res.Header.Clone(), FinalURL: res.Request.URL.String(), RedirectHistory: redirects}
	if c.mimeAllowed(res.Header.Get("Content-Type")) {
		r.Body, err = io.ReadAll(io.LimitReader(res.Body, c.config.MaxResponseSize))
	}
	mu.Lock()
	stats.Duration = time.Since(started)
	stats.DownloadedBytes = int64(len(r.Body))
	r.Statistics = stats
	mu.Unlock()
	return r, err
}

// credentialTransport adds the configured headers and query parameters to each
// request, including every redirect hop and robots.txt, whose URL belongs to
// the crawled site. A linked or redirected host never receives them.
type credentialTransport struct {
	next http.RoundTripper
	c    *Crawler
}

func (t credentialTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	next := t.next
	if next == nil {
		next = http.DefaultTransport
	}
	cfg := t.c.config
	if (len(cfg.Headers) == 0 && len(cfg.QueryParameters) == 0) || !t.c.mayReceiveCredentials(req.URL) {
		return next.RoundTrip(req)
	}
	req = req.Clone(req.Context())
	for k, v := range cfg.Headers {
		if http.CanonicalHeaderKey(k) != "User-Agent" {
			req.Header[http.CanonicalHeaderKey(k)] = append([]string(nil), v...)
		}
	}
	if len(cfg.QueryParameters) > 0 {
		query := req.URL.Query()
		for k, v := range cfg.QueryParameters {
			query[k] = append([]string(nil), v...)
		}
		req.URL.RawQuery = query.Encode()
	}
	return next.RoundTrip(req)
}

// mayReceiveCredentials admits the start URL's host, the hosts that an
// InternalURLs profile adds with MatchWWW and IncludeSubdomains, and
// CredentialHosts. An https crawl never sends credentials over http.
func (c *Crawler) mayReceiveCredentials(u *url.URL) bool {
	if strings.HasPrefix(c.baseURL, "https:") && !strings.EqualFold(u.Scheme, "https") {
		return false
	}
	target := scopeURL(u.String())
	if parsed, err := url.Parse(target); err == nil {
		for _, host := range c.config.CredentialHosts {
			if strings.EqualFold(host, parsed.Hostname()) {
				return true
			}
		}
	}
	site := InternalURLs{BaseURL: c.baseURL}
	switch p := c.config.Profile.(type) {
	case InternalURLs:
		site.MatchWWW, site.IncludeSubdomains = p.MatchWWW, p.IncludeSubdomains
	case *InternalURLs:
		site.MatchWWW, site.IncludeSubdomains = p.MatchWWW, p.IncludeSubdomains
	}
	return site.ShouldCrawl(target)
}

func (c *Crawler) mimeAllowed(contentType string) bool {
	if contentType == "" || len(c.config.AllowedMIMETypes) == 0 {
		return true
	}
	for _, allowed := range c.config.AllowedMIMETypes {
		if strings.Contains(strings.ToLower(contentType), strings.ToLower(allowed)) {
			return true
		}
	}
	return false
}
