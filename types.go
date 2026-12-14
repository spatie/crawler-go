// Package crawler crawls websites with replaceable policies, queues and handlers.
package crawler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type ResourceType string

const (
	Link           ResourceType = "link"
	Image          ResourceType = "image"
	Script         ResourceType = "script"
	Stylesheet     ResourceType = "stylesheet"
	OpenGraphImage ResourceType = "open_graph_image"
)

type FinishReason string

const (
	Completed         FinishReason = "completed"
	CrawlLimitReached FinishReason = "crawl_limit_reached"
	TimeLimitReached  FinishReason = "time_limit_reached"
	Interrupted       FinishReason = "interrupted"
)

// CrawlURL preserves the first discovery, including the original URL spelling.
type CrawlURL struct {
	URL          string       `json:"url"`
	FoundOnURL   string       `json:"found_on_url,omitempty"`
	LinkText     string       `json:"link_text,omitempty"`
	Depth        int          `json:"depth"`
	ResourceType ResourceType `json:"resource_type"`
}

type ExtractedURL struct {
	URL             string
	LinkText        string
	ResourceType    ResourceType
	MalformedReason string
}

type Progress struct {
	URLsCrawled int
	URLsFailed  int
	URLsFound   int
	URLsPending int
}

func (p Progress) URLsProcessed() int { return p.URLsCrawled + p.URLsFailed }

// TransferStatistics reports measured values. Phase timings are nil when unavailable.
type TransferStatistics struct {
	Duration        time.Duration
	DNSLookup       *time.Duration
	Connect         *time.Duration
	TLSHandshake    *time.Duration
	TimeToFirstByte *time.Duration
	RemoteAddr      string
	DownloadedBytes int64
}

type Response struct {
	CrawlURL
	Status          int
	Header          http.Header
	Body            []byte
	FinalURL        string
	RedirectHistory []string
	Statistics      TransferStatistics
	rendered        bool
}

func (r *Response) IsSuccessful() bool              { return r.Status >= 200 && r.Status < 300 }
func (r *Response) IsRedirect() bool                { return r.Status >= 300 && r.Status < 400 }
func (r *Response) WasRedirected() bool             { return len(r.RedirectHistory) != 0 }
func (r *Response) DOM() (*goquery.Document, error) { return parseDocument(r.Body, r.contentType()) }

// contentType describes the body: a renderer writes out the browser's DOM as HTML.
func (r *Response) contentType() string {
	if r.rendered {
		return "text/html; charset=utf-8"
	}
	return r.Header.Get("Content-Type")
}

type CrawledURL struct {
	CrawlURL
	Status int
}

// HTTPError retains the response for failed HTTP statuses, including its bounded body.
type HTTPError struct{ Response *Response }

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d for %s", e.Response.Status, e.Response.URL)
}

// RequestError retains measurements when no HTTP response was received.
// Unwrap preserves errors.Is and errors.As for transport and timeout errors.
type RequestError struct {
	Err        error
	Statistics TransferStatistics
}

func (e *RequestError) Error() string { return e.Err.Error() }
func (e *RequestError) Unwrap() error { return e.Err }

type Failure struct {
	CrawlURL
	Err        error
	Response   *Response
	Statistics TransferStatistics
}

type Observer interface {
	WillCrawl(CrawlURL)
	Crawled(*Response, Progress)
	Failed(Failure, Progress)
	Finished(FinishReason, Progress)
}

// Callbacks implements Observer with optional functions. Callbacks run serially.
type Callbacks struct {
	OnWillCrawl func(CrawlURL)
	OnCrawled   func(*Response, Progress)
	OnFailed    func(Failure, Progress)
	OnFinished  func(FinishReason, Progress)
}

func (o Callbacks) WillCrawl(u CrawlURL) {
	if o.OnWillCrawl != nil {
		o.OnWillCrawl(u)
	}
}
func (o Callbacks) Crawled(r *Response, p Progress) {
	if o.OnCrawled != nil {
		o.OnCrawled(r, p)
	}
}
func (o Callbacks) Failed(f Failure, p Progress) {
	if o.OnFailed != nil {
		o.OnFailed(f, p)
	}
}
func (o Callbacks) Finished(r FinishReason, p Progress) {
	if o.OnFinished != nil {
		o.OnFinished(r, p)
	}
}

type Profile interface{ ShouldCrawl(string) bool }
type ProfileFunc func(string) bool

func (f ProfileFunc) ShouldCrawl(u string) bool { return f(u) }

type Parser interface {
	ExtractURLs(body []byte, baseURL string) ([]ExtractedURL, error)
}
type ParserFunc func([]byte, string) ([]ExtractedURL, error)

func (f ParserFunc) ExtractURLs(b []byte, u string) ([]ExtractedURL, error) { return f(b, u) }

type Renderer interface {
	Render(context.Context, string) ([]byte, error)
}
type RendererFunc func(context.Context, string) ([]byte, error)

func (f RendererFunc) Render(ctx context.Context, u string) ([]byte, error) { return f(ctx, u) }

// FinalURLRenderer is a Renderer that also reports the URL its rendering ended
// at, after redirects and script navigation. The crawler fails a page whose
// final URL is outside the crawl scope and resolves links against it.
type FinalURLRenderer interface {
	Renderer
	RenderFinalURL(context.Context, string) (body []byte, finalURL string, err error)
}

type Throttle interface {
	Wait(context.Context) error
	RecordResponseTime(time.Duration)
}

// FulfilledHandler can replace processing or call next to retain built-in behavior.
// It runs on the scheduler, not in an HTTP worker.
type FulfilledHandler func(context.Context, *Response, func() error) error
type FailedHandler func(context.Context, Failure, func()) error
