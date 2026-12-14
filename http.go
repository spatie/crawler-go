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
	"strings"
	"sync"
	"time"
)

// NewHTTPClient returns an independent client with cookies, verified TLS,
// a 10-second connection/request timeout and at most five redirect hops.
// Customize its Transport for proxies, TLS, connection settings and middleware.
func NewHTTPClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	return &http.Client{Transport: t, Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(_ *http.Request, via []*http.Request) error {
		if len(via) > 5 {
			return &redirectError{}
		}
		return nil
	}}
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
	if c.config.Renderer != nil && len(r.Body) > 0 {
		r.Body, err = c.config.Renderer.Render(ctx, u.URL)
		if err != nil {
			return r, err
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
	req.Header = c.config.Headers.Clone()
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", c.config.UserAgent)
	}
	if len(c.config.QueryParameters) > 0 {
		query := req.URL.Query()
		for k, v := range c.config.QueryParameters {
			query[k] = append([]string(nil), v...)
		}
		req.URL.RawQuery = query.Encode()
	}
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
