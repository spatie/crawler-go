package crawler

import (
	"context"
	"net/http"

	robots "github.com/spatie/robots-txt-go"
)

type robotsPolicy = *robots.Txt

func (c *Crawler) loadRobots(ctx context.Context, origin string) (robotsPolicy, error) {
	copy := *c
	copy.config.AllowedMIMETypes = nil
	copy.config.MaxResponseSize = 2 * 1024 * 1024
	r, err := copy.request(ctx, CrawlURL{URL: origin + "/robots.txt"})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || r.Status >= 400 {
		return robots.ParseTxt(""), nil
	}
	return robots.ParseTxt(string(r.Body)), nil
}

func documentRobots(header http.Header, body []byte) (bool, bool) {
	h := robots.ParseHeaders(header)
	m := robots.ParseMeta(string(body))
	return h.MayIndex() && m.MayIndex(), h.MayFollow() && m.MayFollow()
}
