package crawler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	crawler "github.com/spatie/crawler-go"
)

func TestCrawl(t *testing.T) {
	var visited []string
	configure := func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Concurrency = 1
		c.Client.Transport = crawler.FakeTransport{
			"https://example.com/": {Body: `<a href="/next">Next</a>`},
		}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
			visited = append(visited, r.URL)
		}}}
	}
	reason, err := crawler.Crawl(t.Context(), "https://example.com", configure, func(c *crawler.Config) { c.Limit = 1 })
	if err != nil || reason != crawler.CrawlLimitReached || !reflect.DeepEqual(visited, []string{"https://example.com/"}) {
		t.Fatalf("crawl = %s, %v, visited %v", reason, err, visited)
	}
	if reason, err := crawler.Crawl(t.Context(), "ftp://example.com"); reason != crawler.Interrupted || err == nil {
		t.Fatalf("invalid URL = %s, %v", reason, err)
	}
	want := errors.New("handler failed")
	reason, err = crawler.Crawl(t.Context(), "https://example.com", configure, func(c *crawler.Config) {
		c.FulfilledHandler = func(context.Context, *crawler.Response, func() error) error { return want }
	})
	if reason != crawler.Interrupted || !errors.Is(err, want) {
		t.Fatalf("handler error = %s, %v", reason, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if reason, err := crawler.Crawl(ctx, "https://example.com", configure); reason != crawler.Interrupted || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %s, %v", reason, err)
	}
}

func newCrawler(t *testing.T, base string, configure func(*crawler.Config)) *crawler.Crawler {
	t.Helper()
	c, err := crawler.New(base, configure)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func ExampleCrawler_FoundURLs() {
	c, err := crawler.New("https://example.com", func(c *crawler.Config) {
		c.Client.Transport = crawler.FakeTransport{
			"https://example.com/":      {Body: `<a href="/about">About</a>`},
			"https://example.com/about": {Body: "About page"},
		}
		c.Concurrency = 1
	})
	if err != nil {
		panic(err)
	}
	urls, err := c.FoundURLs(context.Background())
	if err != nil {
		panic(err)
	}
	for _, u := range urls {
		fmt.Println(u.URL, u.Status, u.Depth)
	}
	// Output:
	// https://example.com/ 200 0
	// https://example.com/about 200 1
}

func TestCrawlRobotsResourcesAndFailures(t *testing.T) {
	fakes := crawler.FakeTransport{
		"https://example.com/robots.txt":  {Body: "User-agent: *\nDisallow: /blocked\n"},
		"https://example.com/":            {Body: `<base href="/assets/"><a href="page">Page</a><a href="/blocked">Blocked</a><a rel="nofollow" href="/nofollow">No</a><a href="/hidden">Hidden</a><a href="/frozen">Frozen</a><img src="missing.png"><a href="https:///bad">Bad</a>`},
		"https://example.com/assets/page": {Body: `<a href="/assets/page/#self">Self</a>`},
		"https://example.com/hidden":      {Body: `<meta name="robots" content="noindex"><a href="/child">Child</a>`},
		"https://example.com/frozen":      {Body: `<a href="/not-followed">No</a>`, Header: http.Header{"X-Robots-Tag": {"nofollow"}}},
		"https://example.com/child":       {Body: "Child"},
	}
	var failures []crawler.Failure
	var progress crawler.Progress
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.Client.Transport = fakes
		c.Parser = crawler.LinkParser{ResourceTypes: []crawler.ResourceType{crawler.Image}}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnFailed: func(f crawler.Failure, _ crawler.Progress) { failures = append(failures, f) }, OnFinished: func(_ crawler.FinishReason, p crawler.Progress) { progress = p }}}
	})
	urls, err := c.FoundURLs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]int)
	for _, u := range urls {
		got[u.URL] = u.Status
	}
	want := map[string]int{"https://example.com/": 200, "https://example.com/assets/page": 200, "https://example.com/frozen": 200, "https://example.com/child": 200, "https://example.com/assets/missing.png": 404}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if len(failures) != 2 || progress.URLsCrawled != 4 || progress.URLsFailed != 2 || progress.URLsPending != 0 {
		t.Fatalf("failures %v progress %+v", failures, progress)
	}
	for _, f := range failures {
		if f.ResourceType == crawler.Image {
			var statusErr *crawler.HTTPError
			if !errors.As(f.Err, &statusErr) || f.FoundOnURL != "https://example.com/" || f.Depth != 1 || statusErr.Response.Status != 404 {
				t.Fatalf("asset failure %+v", f)
			}
		}
	}
}

func TestLimitsAndJSONResume(t *testing.T) {
	queue := crawler.NewMemoryQueue()
	fakes := crawler.FakeTransport{"https://example.com/": {Body: `<a href="/one">One</a><a href="/two">Two</a><a href="/three">Three</a>`}}
	var visited []string
	options := func(c *crawler.Config) {
		c.Queue = queue
		c.Client.Transport = fakes
		c.Concurrency = 10
		c.LimitPerExecution = 2
		c.Limit = 3
		c.Observers = []crawler.Observer{crawler.Callbacks{OnWillCrawl: func(u crawler.CrawlURL) { visited = append(visited, u.URL) }}}
	}
	c := newCrawler(t, "https://example.com", options)
	reason, err := c.Start(context.Background())
	if err != nil || reason != crawler.CrawlLimitReached || len(visited) != 2 {
		t.Fatalf("%s %v %v", reason, err, visited)
	}
	data, err := json.Marshal(queue)
	if err != nil {
		t.Fatal(err)
	}
	queue = crawler.NewMemoryQueue()
	if err = json.Unmarshal(data, queue); err != nil {
		t.Fatal(err)
	}
	c = newCrawler(t, "https://example.com", options)
	reason, err = c.Start(context.Background())
	if err != nil || reason != crawler.CrawlLimitReached || len(visited) != 3 {
		t.Fatalf("%s %v %v", reason, err, visited)
	}
	_, err = c.Start(context.Background())
	if err != nil || len(visited) != 3 {
		t.Fatalf("refetched %v %v", visited, err)
	}
	counts, _ := queue.Counts()
	if counts.Processed != 3 || counts.Pending != 0 {
		t.Fatalf("%+v", counts)
	}
}

func TestZeroAndDepthLimits(t *testing.T) {
	for _, tc := range []struct{ limit, depth, want int }{{0, -1, 0}, {-1, 0, 1}, {-1, 1, 2}, {-1, 2, 3}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
				c.Limit = tc.limit
				c.MaxDepth = tc.depth
				c.Client.Transport = crawler.FakeTransport{
					"https://example.com/": {Body: `<a href="/one">One</a>`}, "https://example.com/one": {Body: `<a href="/two">Two</a>`}, "https://example.com/two": {Body: "End"},
				}
			})
			urls, err := c.FoundURLs(context.Background())
			if err != nil || len(urls) != tc.want {
				t.Fatalf("urls %v error %v", urls, err)
			}
		})
	}
}

func TestHTTPRequestsRetriesRedirectsAndBodies(t *testing.T) {
	var retries atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "custom-bot" || r.Header.Get("Authorization") != "Bearer example" || r.URL.Query().Get("lang") != "nl" {
			t.Errorf("request headers or query missing: %v %v", r.Header, r.URL)
		}
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: custom-bot\nDisallow: /private")
		case "/":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "yes"})
			http.Redirect(w, r, "/dir/final?lang=nl", http.StatusFound)
		case "/dir/final":
			fmt.Fprint(w, `<a href="retry">Retry</a><a href="binary">Binary</a><a href="large">Large</a><a href="/private">Private</a>`)
		case "/dir/retry":
			if retries.Add(1) < 3 {
				w.WriteHeader(503)
				return
			}
			if cookie, e := r.Cookie("session"); e != nil || cookie.Value != "yes" {
				t.Error("missing cookie")
			}
			fmt.Fprint(w, "OK")
		case "/dir/binary":
			w.Header().Set("Content-Type", "audio/mpeg")
			fmt.Fprint(w, `<a href="not-a-page">No</a>`)
		case "/dir/large":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, strings.Repeat("x", 500))
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	var responses []*crawler.Response
	c := newCrawler(t, srv.URL, func(c *crawler.Config) {
		c.Headers.Set("User-Agent", "custom-bot")
		c.Headers.Set("Authorization", "Bearer example")
		c.QueryParameters.Set("lang", "nl")
		c.Retries = 2
		c.RetryDelay = time.Millisecond
		c.MaxResponseSize = 160
		c.AllowedMIMETypes = []string{"text/html", "text/plain"}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) { responses = append(responses, r) }}}
	})
	reason, err := c.Start(context.Background())
	if err != nil || reason != crawler.Completed {
		t.Fatalf("%s %v", reason, err)
	}
	if retries.Load() != 3 || len(responses) != 4 {
		t.Fatalf("retries %d responses %v", retries.Load(), responses)
	}
	for _, r := range responses {
		switch {
		case r.Depth == 0:
			if !r.WasRedirected() || len(r.RedirectHistory) != 1 || !strings.Contains(r.FinalURL, "/dir/final") {
				t.Fatalf("redirect %+v", r)
			}
			if r.Statistics.TimeToFirstByte == nil || r.Statistics.RemoteAddr == "" || r.Statistics.Duration <= 0 {
				t.Fatalf("statistics %+v", r.Statistics)
			}
		case strings.HasSuffix(r.URL, "binary"):
			if len(r.Body) != 0 {
				t.Fatalf("binary body %q", r.Body)
			}
		case strings.HasSuffix(r.URL, "large"):
			if len(r.Body) != 160 {
				t.Fatalf("large body %d", len(r.Body))
			}
		}
	}
}

func TestCancellationReleasesClaimsAndTimeLimit(t *testing.T) {
	for _, mode := range []string{"cancel", "time", "robots-cancel", "robots-time"} {
		t.Run(mode, func(t *testing.T) {
			loadingRobots := strings.HasPrefix(mode, "robots-")
			cancelled := strings.HasSuffix(mode, "cancel")
			started := make(chan struct{}, 2)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !loadingRobots && r.URL.Path == "/" {
					fmt.Fprint(w, `<a href="/slow-a">A</a><a href="/slow-b">B</a>`)
					return
				}
				started <- struct{}{}
				<-r.Context().Done()
			}))
			defer srv.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			queue := crawler.NewMemoryQueue()
			c := newCrawler(t, srv.URL, func(c *crawler.Config) {
				c.Queue = queue
				c.IgnoreRobots = !loadingRobots
				if !cancelled {
					c.TimeLimitPerExecution = 200 * time.Millisecond
				}
			})
			if cancelled {
				go func() { <-started; cancel() }()
			}
			reason, err := c.Start(ctx)
			if cancelled {
				if reason != crawler.Interrupted || !errors.Is(err, context.Canceled) {
					t.Fatalf("%s %v", reason, err)
				}
			} else if reason != crawler.TimeLimitReached || err != nil {
				t.Fatalf("%s %v", reason, err)
			}
			counts, _ := queue.Counts()
			want := crawler.QueueCounts{Found: 3, Processed: 1, Pending: 2}
			if loadingRobots {
				want = crawler.QueueCounts{}
			}
			if counts != want {
				t.Fatalf("%+v", counts)
			}
		})
	}
}

type customProfile struct{}

func (customProfile) ShouldCrawl(u string) bool {
	return !strings.Contains(u, "deny") && !strings.Contains(u, "forced")
}

type customQueue struct{ *crawler.MemoryQueue }

func TestReplacementContracts(t *testing.T) {
	queue := &customQueue{crawler.NewMemoryQueue()}
	var seen []string
	var rendered, parsed, handled, failedHandled int
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.Queue = queue
		c.Profile = customProfile{}
		c.Concurrency = 1
		c.IgnoreRobots = true
		c.AlwaysCrawl = []string{"*/forced"}
		c.NeverCrawl = []string{"*/forced", "*/never"}
		c.Client.Transport = crawler.FakeTransport{"https://example.com/": {Body: "original"}, "https://example.com/forced": {Body: "forced"}}
		c.Renderer = crawler.RendererFunc(func(_ context.Context, u string) ([]byte, error) { rendered++; return []byte("rendered " + u), nil })
		c.Parser = crawler.ParserFunc(func(b []byte, u string) ([]crawler.ExtractedURL, error) {
			parsed++
			if !strings.HasPrefix(string(b), "rendered") {
				t.Error("renderer not used")
			}
			if u != "https://example.com/" {
				return nil, nil
			}
			return []crawler.ExtractedURL{{URL: u + "deny"}, {URL: u + "forced"}, {URL: u + "never"}, {URL: u + "missing"}}, nil
		})
		c.FulfilledHandler = func(_ context.Context, r *crawler.Response, next func() error) error {
			handled++
			r.Header.Set("X-Handler", "yes")
			return next()
		}
		c.FailedHandler = func(_ context.Context, f crawler.Failure, next func()) error { failedHandled++; next(); return nil }
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
			if r.Header.Get("X-Handler") != "yes" {
				t.Error("handler not used")
			}
			seen = append(seen, r.URL)
		}}}
	})
	reason, err := c.Start(context.Background())
	if err != nil || reason != crawler.Completed {
		t.Fatalf("%s %v", reason, err)
	}
	sort.Strings(seen)
	if !reflect.DeepEqual(seen, []string{"https://example.com/", "https://example.com/forced"}) || rendered != 2 || parsed != 2 || handled != 2 || failedHandled != 1 {
		t.Fatalf("%v render=%d parse=%d handle=%d failed=%d", seen, rendered, parsed, handled, failedHandled)
	}
	counts, _ := queue.Counts()
	if counts.Processed != 3 {
		t.Fatalf("replacement queue %+v", counts)
	}
}

func TestShouldStopDrainsActiveResults(t *testing.T) {
	queue := crawler.NewMemoryQueue()
	var results int
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.Queue = queue
		c.Concurrency = 3
		c.IgnoreRobots = true
		c.ShouldStop = func(p crawler.Progress) bool { return p.URLsCrawled >= 2 }
		c.Client.Transport = crawler.FakeTransport{
			"https://example.com/":  {Body: `<a href="/a">A</a><a href="/b">B</a><a href="/c">C</a>`},
			"https://example.com/a": {Body: `<a href="/child-a">A</a>`},
			"https://example.com/b": {Body: `<a href="/child-b">B</a>`},
			"https://example.com/c": {Body: `<a href="/child-c">C</a>`},
		}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(*crawler.Response, crawler.Progress) { results++ }}}
	})
	reason, err := c.Start(context.Background())
	counts, _ := queue.Counts()
	if reason != crawler.Interrupted || err != nil || results != 4 || counts.Pending != 3 || counts.Processed != 4 {
		t.Fatalf("reason=%s err=%v results=%d counts=%+v", reason, err, results, counts)
	}
}

func TestBodyPrefixDoesNotWaitForEOF(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, strings.Repeat("x", 64))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	var body []byte
	// The server never ends its body. A full-body read would time out instead.
	c := newCrawler(t, srv.URL, func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.MaxResponseSize = 32
		c.Client.Timeout = time.Second
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) { body = r.Body }}}
	})
	_, err := c.Start(context.Background())
	if err != nil || string(body) != strings.Repeat("x", 32) {
		t.Fatalf("body=%q err=%v", body, err)
	}
}

func TestHandlerAndStorageErrorsAreReturned(t *testing.T) {
	want := errors.New("backend unavailable")
	for _, kind := range []string{"fulfilled", "failed", "storage"} {
		t.Run(kind, func(t *testing.T) {
			var finish crawler.FinishReason
			c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
				c.IgnoreRobots = true
				c.Client.Transport = crawler.FakeTransport{"https://example.com/": {Body: "Hello"}}
				c.Observers = []crawler.Observer{crawler.Callbacks{OnFinished: func(r crawler.FinishReason, _ crawler.Progress) { finish = r }}}
				switch kind {
				case "fulfilled":
					c.FulfilledHandler = func(context.Context, *crawler.Response, func() error) error { return want }
				case "failed":
					c.Client.Transport = crawler.FakeTransport{}
					c.FailedHandler = func(context.Context, crawler.Failure, func()) error { return want }
				case "storage":
					c.Queue = errorQueue{crawler.NewMemoryQueue(), want}
				}
			})
			reason, err := c.Start(context.Background())
			if reason != crawler.Interrupted || finish != reason || !errors.Is(err, want) {
				t.Fatalf("%s %s %v", reason, finish, err)
			}
		})
	}
}

type errorQueue struct {
	*crawler.MemoryQueue
	err error
}

func (q errorQueue) Add(crawler.CrawlURL) error { return q.err }

func TestRequestTimeoutRetainsStatistics(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()
	var failure crawler.Failure
	c := newCrawler(t, srv.URL, func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Client.Timeout = 20 * time.Millisecond
		c.Observers = []crawler.Observer{crawler.Callbacks{OnFailed: func(f crawler.Failure, _ crawler.Progress) { failure = f }}}
	})
	reason, err := c.Start(context.Background())
	if err != nil || reason != crawler.Completed || !errors.Is(failure.Err, context.DeadlineExceeded) || failure.Response != nil || failure.Statistics.Duration <= 0 {
		t.Fatalf("%s %v %+v", reason, err, failure)
	}
}

func TestRequestsPreserveUnconfiguredQueryStrings(t *testing.T) {
	const query = "z=first&a=a%20b&a=a+b&flag&signature=%2f"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != query {
			t.Errorf("query = %q, want %q", r.URL.RawQuery, query)
		}
		fmt.Fprint(w, "page")
	}))
	defer server.Close()
	c := newCrawler(t, server.URL+"/?"+query, func(c *crawler.Config) { c.IgnoreRobots = true })
	urls, err := c.FoundURLs(t.Context())
	if err != nil || len(urls) != 1 || urls[0].Status != http.StatusOK {
		t.Fatalf("URLs = %v, error = %v", urls, err)
	}
}

func TestCloudflareRenderer(t *testing.T) {
	for _, tc := range []struct {
		path  string
		limit int64
		want  string
		fails bool
	}{
		{"/ok", 0, "<h1>Rendered</h1>", false}, {"/invalid", 0, "", true}, {"/http-error", 0, "", true}, {"/ok", 5, "", true},
	} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]string
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload["url"] != "https://example.com/" || r.Method != "POST" {
					t.Errorf("bad render request: %v %v", payload, err)
				}
				switch r.URL.Path {
				case "/ok":
					fmt.Fprint(w, `{"content":"<h1>Rendered</h1>"}`)
				case "/invalid":
					fmt.Fprint(w, "not JSON")
				default:
					w.WriteHeader(503)
				}
			}))
			defer srv.Close()
			r := crawler.CloudflareRenderer{Endpoint: srv.URL + tc.path, MaxResponseSize: tc.limit}
			got, err := r.Render(context.Background(), "https://example.com/")
			if (err != nil) != tc.fails || string(got) != tc.want {
				t.Fatalf("%q %v", got, err)
			}
		})
	}
}

// delayTransport answers the listed paths only after the given delay.
type delayTransport struct {
	next   http.RoundTripper
	delays map[string]time.Duration
}

func (d delayTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if delay := d.delays[req.URL.Path]; delay > 0 {
		time.Sleep(delay)
	}
	return d.next.RoundTrip(req)
}

func TestDepthLimitUsesShortestPathWithConcurrency(t *testing.T) {
	// /x is linked from /slow at depth 2 and from /fast/deep at depth 3.
	var crawled []string
	var mu sync.Mutex
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Concurrency = 10
		c.MaxDepth = 3
		c.Client.Transport = delayTransport{crawler.FakeTransport{
			"https://example.com/":          {Body: `<a href="/fast">Fast</a><a href="/slow">Slow</a>`},
			"https://example.com/fast":      {Body: `<a href="/fast/deep">Deep</a>`},
			"https://example.com/fast/deep": {Body: `<a href="/x">X</a>`},
			"https://example.com/slow":      {Body: `<a href="/x">X</a>`},
			"https://example.com/x":         {Body: `<a href="/x/child">Child</a>`},
			"https://example.com/x/child":   {Body: "Child"},
		}, map[string]time.Duration{"/slow": 200 * time.Millisecond}}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
			mu.Lock()
			crawled = append(crawled, r.URL)
			mu.Unlock()
		}}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(crawled, " "), "https://example.com/x/child") {
		t.Fatalf("page within the depth limit was skipped: %v", crawled)
	}
}

func TestRendererSkipsRedirectsThatWereNotFollowed(t *testing.T) {
	var rendered []string
	var mu sync.Mutex
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Client.Transport = crawler.FakeTransport{"https://example.com/": {
			Status: http.StatusFound, Body: "Moved", Header: http.Header{"Location": {"https://internal.example/"}},
		}}
		c.Client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		c.Renderer = crawler.RendererFunc(func(_ context.Context, u string) ([]byte, error) {
			mu.Lock()
			rendered = append(rendered, u)
			mu.Unlock()
			return []byte("rendered"), nil
		})
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(rendered) != 0 {
		t.Fatalf("rendered a redirect response: %v", rendered)
	}
}

func TestRobotsTxtIsCappedAtALineBoundary(t *testing.T) {
	head := "User-agent: *\nDisallow: /early\n"
	// The second rule crosses 2 MiB, where an earlier cap cut it to "Disallow: /".
	padding := "#" + strings.Repeat("x", 2*1024*1024-len(head)-len("Disallow: /")-2) + "\n"
	var crawled []string
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.Concurrency = 1
		c.Client.Transport = crawler.FakeTransport{
			"https://example.com/robots.txt": {Body: head + padding + "Disallow: /blocked\n", Header: http.Header{"Content-Type": {"text/plain"}}},
			"https://example.com/":           {Body: `<a href="/early">Early</a><a href="/other">Other</a>`},
			"https://example.com/early":      {Body: "Early"},
			"https://example.com/other":      {Body: "Other"},
		}
		c.Observers = []crawler.Observer{crawler.Callbacks{OnCrawled: func(r *crawler.Response, _ crawler.Progress) { crawled = append(crawled, r.URL) }}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(crawled, " "); got != "https://example.com/ https://example.com/other" {
		t.Fatalf("crawled %s", got)
	}
}

func TestLimitCapsTheQueue(t *testing.T) {
	var links strings.Builder
	for i := range 1000 {
		fmt.Fprintf(&links, `<a href="/%d">%d</a>`, i, i)
	}
	queue := crawler.NewMemoryQueue()
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Queue = queue
		c.Limit = 3
		c.LimitPerExecution = 1
		c.Client.Transport = crawler.FakeTransport{"https://example.com/": {Body: links.String()}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if counts, _ := queue.Counts(); counts.Found != 3 {
		t.Fatalf("queue holds %d URLs for a limit of 3", counts.Found)
	}
}

func TestFoundURLsSkipsMalformedLinks(t *testing.T) {
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Limit = 1
		c.Client.Transport = crawler.FakeTransport{"https://example.com/": {Body: strings.Repeat(`<a href="https:///bad">Bad</a><a href="http://[::1">Bad</a>`, 100)}}
	})
	urls, err := c.FoundURLs(t.Context())
	if err != nil || len(urls) != 1 {
		t.Fatalf("collected %d URLs for a limit of 1: %v", len(urls), err)
	}
}

func TestParserErrorsFailOnlyTheirPage(t *testing.T) {
	var failed []string
	var crawled []string
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Concurrency = 1
		c.Client.Transport = crawler.FakeTransport{
			"https://example.com/":     {Body: `<a href="/deep">Deep</a><a href="/next">Next</a>`},
			"https://example.com/deep": {Body: strings.Repeat("<div>", 1000) + `<a href="/x">X</a>`},
			"https://example.com/next": {Body: "Next"},
		}
		c.Observers = []crawler.Observer{crawler.Callbacks{
			OnFailed:  func(f crawler.Failure, _ crawler.Progress) { failed = append(failed, f.URL) },
			OnCrawled: func(r *crawler.Response, _ crawler.Progress) { crawled = append(crawled, r.URL) },
		}}
	})
	reason, err := c.Start(t.Context())
	if err != nil || reason != crawler.Completed {
		t.Fatalf("%s %v", reason, err)
	}
	if strings.Join(failed, " ") != "https://example.com/deep" || len(crawled) != 2 {
		t.Fatalf("failed %v crawled %v", failed, crawled)
	}
}

func TestRenderedPagesStayInCrawlScope(t *testing.T) {
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		json.NewDecoder(r.Body).Decode(&payload)
		switch payload["url"] {
		case "https://example.com/":
			fmt.Fprint(w, `{"content":"<a href=\"/away\">A</a><a href=\"/moved\">M</a>","url":"https://example.com/#top"}`)
		case "https://example.com/away":
			fmt.Fprint(w, `{"content":"<a href=\"/secret\">S</a>","url":"https://internal.example/"}`)
		default:
			fmt.Fprint(w, `{"content":"<a href=\"next\">N</a>","url":"https://example.com/new/"}`)
		}
	}))
	defer endpoint.Close()
	var failed, crawled []string
	var mu sync.Mutex
	c := newCrawler(t, "https://example.com", func(c *crawler.Config) {
		c.IgnoreRobots = true
		c.Profile = crawler.InternalURLs{BaseURL: "https://example.com"}
		c.MaxDepth = 2
		c.Client.Transport = crawler.FakeTransport{
			"https://example.com/": {Body: "page"}, "https://example.com/away": {Body: "page"},
			"https://example.com/moved": {Body: "page"}, "https://example.com/new/next": {Body: "page"},
		}
		c.Renderer = crawler.CloudflareRenderer{Endpoint: endpoint.URL}
		c.Observers = []crawler.Observer{crawler.Callbacks{
			OnFailed: func(f crawler.Failure, _ crawler.Progress) { mu.Lock(); failed = append(failed, f.URL); mu.Unlock() },
			OnCrawled: func(r *crawler.Response, _ crawler.Progress) {
				mu.Lock()
				crawled = append(crawled, r.URL)
				mu.Unlock()
			},
		}}
	})
	if _, err := c.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	sort.Strings(crawled)
	if strings.Join(failed, " ") != "https://example.com/away" || strings.Join(crawled, " ") != "https://example.com/ https://example.com/moved https://example.com/new/next" {
		t.Fatalf("failed %v crawled %v", failed, crawled)
	}
}
