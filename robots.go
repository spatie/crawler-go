package crawler

import (
	"bytes"
	"context"
	"net/http"

	robots "github.com/spatie/robots-txt-go"
)

type robotsPolicy = *robots.Txt

// maxRobotsSize is the 500 KiB that RFC 9309 requires crawlers to parse.
const maxRobotsSize = 500 * 1024

func (c *Crawler) loadRobots(ctx context.Context, origin string) (robotsPolicy, error) {
	copy := *c
	copy.config.AllowedMIMETypes = nil
	copy.config.MaxResponseSize = maxRobotsSize + 1
	r, err := copy.request(ctx, CrawlURL{URL: origin + "/robots.txt"})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || r.Status >= 400 {
		return robots.ParseTxt(""), nil
	}
	body := r.Body
	if len(body) > maxRobotsSize {
		// A rule cut short at the limit would match more URLs than the site
		// meant, so the line that crosses the limit is ignored.
		body = body[:max(0, bytes.LastIndexByte(body[:maxRobotsSize], '\n'))]
	}
	return robots.ParseTxt(string(body)), nil
}

func documentRobots(header http.Header, body []byte) (bool, bool) {
	h := robots.ParseHeaders(header)
	m := robots.ParseMeta(string(body))
	return h.MayIndex() && m.MayIndex(), h.MayFollow() && m.MayFollow()
}
