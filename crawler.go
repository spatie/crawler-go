package crawler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config callbacks passed to New modify defaults. Configure before Start and do
// not mutate configuration, queues or observers concurrently with a crawl.
type Config struct {
	Client *http.Client
	// Headers and QueryParameters are credentials: only the crawled site
	// receives them. A User-Agent header goes to every host.
	Headers         http.Header
	QueryParameters url.Values
	// CredentialHosts also receive Headers and QueryParameters.
	CredentialHosts       []string
	UserAgent             string
	Concurrency           int
	MaxDepth              int
	Limit                 int
	LimitPerExecution     int
	TimeLimit             time.Duration
	TimeLimitPerExecution time.Duration
	MaxResponseSize       int64
	AllowedMIMETypes      []string
	DefaultScheme         string
	IgnoreRobots          bool
	Profile               Profile
	AlwaysCrawl           []string
	NeverCrawl            []string
	Queue                 Queue
	Parser                Parser
	Renderer              Renderer
	Throttle              Throttle
	Delay                 time.Duration
	Retries               int
	RetryDelay            time.Duration
	Observers             []Observer
	FulfilledHandler      FulfilledHandler
	FailedHandler         FailedHandler
	ShouldStop            func(Progress) bool
}

func DefaultConfig() Config {
	return Config{
		UserAgent: "*", Concurrency: 10, MaxDepth: -1, Limit: -1, LimitPerExecution: -1,
		TimeLimit: -1, TimeLimitPerExecution: -1, MaxResponseSize: 2 * 1024 * 1024,
		DefaultScheme: "https", Profile: AllURLs{}, Queue: NewMemoryQueue(),
		Parser: LinkParser{}, Headers: make(http.Header), QueryParameters: make(url.Values),
		Client: NewHTTPClient(), RetryDelay: 500 * time.Millisecond,
	}
}

type Crawler struct {
	baseURL string
	config  Config
}

func New(baseURL string, options ...func(*Config)) (*Crawler, error) {
	cfg := DefaultConfig()
	for _, option := range options {
		option(&cfg)
	}
	if !strings.Contains(baseURL, "://") {
		baseURL = cfg.DefaultScheme + "://" + baseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("base URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return nil, fmt.Errorf("base URL must be an HTTP(S) URL without credentials")
	}
	if u.Path == "" {
		u.Path = "/"
	}
	u.Fragment = ""
	if cfg.Concurrency < 1 || cfg.MaxResponseSize < 0 || cfg.Retries < 0 || cfg.Delay < 0 || cfg.RetryDelay < 0 {
		return nil, fmt.Errorf("concurrency must be positive, response size, retries and delays must be nonnegative")
	}
	if cfg.Client == nil || cfg.Queue == nil || cfg.Profile == nil || cfg.Parser == nil {
		return nil, fmt.Errorf("client, queue, profile and parser are required")
	}
	return &Crawler{u.String(), cfg}, nil
}

// Crawl configures and starts a crawl. Use New to reuse a crawler or its queue.
func Crawl(ctx context.Context, baseURL string, options ...func(*Config)) (FinishReason, error) {
	c, err := New(baseURL, options...)
	if err != nil {
		return Interrupted, err
	}
	return c.Start(ctx)
}

func (c *Crawler) BaseURL() string { return c.baseURL }

type crawlResult struct {
	url      CrawlURL
	response *Response
	err      error
}

// Start blocks until all workers stop. Per-URL failures go to observers, while
// configuration, queue and handler errors are returned. Cancellation releases
// unfinished claims for a later execution and returns the context error.
func (c *Crawler) Start(ctx context.Context) (reason FinishReason, err error) {
	cfg, q := c.config, c.config.Queue
	started := time.Now()
	elapsed, err := q.Elapsed()
	if err != nil {
		return Interrupted, err
	}
	counts, err := q.Counts()
	if err != nil {
		return Interrupted, err
	}
	prior := counts.Processed
	var crawled, failed, attempted int
	progress := func() (Progress, error) {
		counts, e := q.Counts()
		return Progress{crawled, failed, counts.Found, counts.Pending}, e
	}
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer func() {
		if ctx.Err() != nil {
			err = errors.Join(err, ctx.Err())
		} else if workCtx.Err() == context.DeadlineExceeded && (err == nil || errors.Is(err, context.DeadlineExceeded)) {
			reason, err = TimeLimitReached, nil
		}
		err = errors.Join(err, q.AddElapsed(time.Since(started)))
		p, e := progress()
		err = errors.Join(err, e)
		if err != nil {
			reason = Interrupted
		}
		for _, o := range cfg.Observers {
			o.Finished(reason, p)
		}
	}()
	remaining := time.Duration(-1)
	if cfg.TimeLimit >= 0 {
		remaining = cfg.TimeLimit - elapsed
		if remaining < 0 {
			remaining = 0
		}
	}
	if cfg.TimeLimitPerExecution >= 0 && (remaining < 0 || cfg.TimeLimitPerExecution < remaining) {
		remaining = cfg.TimeLimitPerExecution
	}
	if remaining >= 0 {
		var stop context.CancelFunc
		workCtx, stop = context.WithTimeout(workCtx, remaining)
		defer stop()
	}
	if workCtx.Err() != nil {
		if ctx.Err() != nil {
			return Interrupted, ctx.Err()
		}
		return TimeLimitReached, nil
	}
	robots := make(map[string]robotsPolicy)
	allowed := func(u CrawlURL) (bool, error) {
		parsed, e := url.Parse(u.URL)
		if e != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil {
			return false, nil
		}
		if cfg.MaxDepth >= 0 && u.Depth > cfg.MaxDepth {
			return false, nil
		}
		target := scopeURL(u.URL)
		if matches(cfg.AlwaysCrawl, target) {
			return true, nil
		}
		if !c.inScope(target) {
			return false, nil
		}
		if !cfg.IgnoreRobots {
			normalized, _ := url.Parse(target)
			origin := normalized.Scheme + "://" + normalized.Host
			policy, ok := robots[origin]
			if !ok {
				policy, e = c.loadRobots(workCtx, origin)
				if e != nil {
					return false, e
				}
				robots[origin] = policy
			}
			return policy.Allows(target, c.userAgent()), nil
		}
		return true, nil
	}
	add := func(u CrawlURL) error {
		if len(u.URL) > maxURLLength {
			return nil
		}
		// URLs already found fill the total limit, so this one would never be crawled.
		if cfg.Limit >= 0 {
			counts, e := q.Counts()
			if e != nil {
				return e
			}
			if counts.Found >= cfg.Limit {
				return nil
			}
		}
		ok, e := allowed(u)
		if e != nil {
			return e
		}
		if ok {
			return q.Add(u)
		}
		return nil
	}
	if err = add(CrawlURL{URL: c.baseURL, ResourceType: Link}); err != nil {
		return Interrupted, err
	}
	results := make(chan crawlResult, cfg.Concurrency)
	active := 0
	poolDepth := 0
	stopping := false
	reason = Completed
	notifyFailure := func(f Failure) error {
		var progressErr error
		next := func() {
			failed++
			p, e := progress()
			if e != nil {
				progressErr = e
				return
			}
			for _, o := range cfg.Observers {
				o.Failed(f, p)
			}
		}
		if cfg.FailedHandler != nil {
			return errors.Join(cfg.FailedHandler(workCtx, f, next), progressErr)
		}
		next()
		return progressErr
	}
	handle := func(r *Response) error {
		next := func() error {
			mayIndex, mayFollow := true, true
			if len(r.Body) > 0 && !cfg.IgnoreRobots {
				mayIndex, mayFollow = documentRobots(r.Header, r.Body)
			}
			var links []ExtractedURL
			if mayFollow && len(r.Body) > 0 {
				var e error
				// A page whose links cannot be extracted, for example because it
				// nests too deeply, fails on its own instead of stopping the crawl.
				parser := cfg.Parser
				switch p := parser.(type) {
				case LinkParser:
					p.contentType = r.contentType()
					parser = p
				case *LinkParser:
					copy := *p
					copy.contentType = r.contentType()
					parser = copy
				}
				if links, e = parser.ExtractURLs(r.Body, r.FinalURL); e != nil {
					return notifyFailure(Failure{CrawlURL: r.CrawlURL, Err: fmt.Errorf("extract URLs: %w", e), Response: r, Statistics: r.Statistics})
				}
			}
			if mayIndex {
				crawled++
				p, e := progress()
				if e != nil {
					return e
				}
				for _, o := range cfg.Observers {
					o.Crawled(r, p)
				}
			}
			for _, link := range links {
				kind := link.ResourceType
				if kind == "" {
					kind = Link
				}
				u := CrawlURL{link.URL, r.FinalURL, link.LinkText, r.Depth + 1, kind}
				if link.MalformedReason != "" {
					if e := notifyFailure(Failure{CrawlURL: u, Err: fmt.Errorf("malformed URL %q: %s", link.URL, link.MalformedReason)}); e != nil {
						return e
					}
					continue
				}
				if e := add(u); e != nil {
					return e
				}
			}
			return nil
		}
		if cfg.FulfilledHandler != nil {
			return cfg.FulfilledHandler(workCtx, r, next)
		}
		return next()
	}
	for {
		for !stopping && active < cfg.Concurrency {
			p, e := progress()
			if e != nil {
				err = e
				stopping = true
				break
			}
			switch {
			case ctx.Err() != nil:
				reason = Interrupted
				err = ctx.Err()
				stopping = true
			case workCtx.Err() != nil:
				reason = TimeLimitReached
				stopping = true
			case cfg.ShouldStop != nil && cfg.ShouldStop(p):
				reason = Interrupted
				stopping = true
			case (cfg.Limit >= 0 && prior+attempted >= cfg.Limit) || (cfg.LimitPerExecution >= 0 && attempted >= cfg.LimitPerExecution):
				reason = CrawlLimitReached
				stopping = true
			}
			if stopping {
				break
			}
			u, ok, e := q.Claim()
			if e != nil {
				err = e
				stopping = true
				break
			}
			if !ok {
				break
			}
			// A URL keeps the depth of its first discovery. With a depth limit that
			// must be its shortest path, so a deeper URL only starts once every
			// shallower request has been handled and its links are queued.
			if cfg.MaxDepth >= 0 {
				if active == 0 {
					poolDepth = u.Depth
				} else if u.Depth > poolDepth {
					if e = q.Release(u); e != nil {
						err = e
						stopping = true
					}
					break
				}
			}
			ok, e = allowed(u)
			if e != nil {
				err = errors.Join(e, q.Release(u))
				stopping = true
				break
			}
			if !ok {
				if e = q.Complete(u); e != nil {
					err = e
					stopping = true
				}
				continue
			}
			for _, o := range cfg.Observers {
				o.WillCrawl(u)
			}
			attempted++
			active++
			go func(u CrawlURL) { r, e := c.fetch(workCtx, u); results <- crawlResult{u, r, e} }(u)
		}
		if err != nil {
			cancel()
		}
		if active == 0 {
			break
		}
		res := <-results
		active--
		if workCtx.Err() != nil || err != nil {
			err = errors.Join(err, q.Release(res.url))
			if ctx.Err() != nil {
				reason = Interrupted
				err = errors.Join(err, ctx.Err())
			} else if err == nil && workCtx.Err() == context.DeadlineExceeded {
				reason = TimeLimitReached
			}
			stopping = true
			cancel()
			continue
		}
		if e := q.Complete(res.url); e != nil {
			err = e
			stopping = true
			cancel()
			continue
		}
		if cfg.Throttle != nil && res.response != nil {
			cfg.Throttle.RecordResponseTime(res.response.Statistics.Duration)
		}
		if res.err != nil {
			f := Failure{CrawlURL: res.url, Err: res.err, Response: res.response}
			if res.response != nil {
				f.Statistics = res.response.Statistics
			} else {
				var requestErr *RequestError
				if errors.As(res.err, &requestErr) {
					f.Statistics = requestErr.Statistics
				}
			}
			err = notifyFailure(f)
		} else {
			err = handle(res.response)
		}
		if err == nil {
			if cfg.Throttle != nil {
				err = cfg.Throttle.Wait(workCtx)
			} else {
				err = wait(workCtx, cfg.Delay)
			}
			if workCtx.Err() != nil {
				if ctx.Err() != nil {
					reason = Interrupted
					err = ctx.Err()
				} else {
					reason = TimeLimitReached
					err = nil
				}
				stopping = true
			}
		}
		if err != nil {
			reason = Interrupted
			stopping = true
			cancel()
		}
	}
	if ctx.Err() != nil {
		return Interrupted, errors.Join(err, ctx.Err())
	}
	return reason, err
}

// FoundURLs collects successes and failures while retaining registered observers.
func (c *Crawler) FoundURLs(ctx context.Context) ([]CrawledURL, error) {
	copy := *c
	var urls []CrawledURL
	requested := make(map[string]bool)
	collector := Callbacks{
		OnWillCrawl: func(u CrawlURL) { requested[u.URL] = true },
		OnCrawled: func(r *Response, _ Progress) {
			delete(requested, r.URL)
			urls = append(urls, CrawledURL{r.CrawlURL, r.Status})
		},
		OnFailed: func(f Failure, _ Progress) {
			// Malformed links fail without a request, so neither Limit nor the
			// queue's deduplication bounds them. Only requested URLs are kept.
			if !requested[f.URL] {
				return
			}
			delete(requested, f.URL)
			status := 0
			if f.Response != nil {
				status = f.Response.Status
			}
			urls = append(urls, CrawledURL{f.CrawlURL, status})
		},
	}
	copy.config.Observers = append(append([]Observer{}, c.config.Observers...), collector)
	_, err := copy.Start(ctx)
	return urls, err
}

// maxURLLength bounds the memory each queued URL takes, so the crawl limits
// bound the memory of a crawl. RFC 9110 recommends supporting 8000 octets.
const maxURLLength = 8192

// inScope reports whether the always/never patterns and the profile admit a URL.
// It also guards requests that bypass the queue, such as redirect hops. Checks
// see the normalized URL, while observers still receive the URL as found.
func (c *Crawler) inScope(raw string) bool {
	raw = scopeURL(raw)
	if matches(c.config.AlwaysCrawl, raw) {
		return true
	}
	// A URL too long to be matched cannot be shown to fall outside the
	// NeverCrawl patterns, so it is excluded rather than let through.
	if len(raw) > maxPatternURLLength && len(c.config.NeverCrawl) > 0 {
		return false
	}
	return !matches(c.config.NeverCrawl, raw) && c.config.Profile.ShouldCrawl(raw)
}

func (c *Crawler) userAgent() string {
	if v := c.config.Headers.Get("User-Agent"); v != "" {
		return v
	}
	return c.config.UserAgent
}

func wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
