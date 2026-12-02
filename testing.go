package crawler

import (
	"io"
	"net/http"
	"strings"
)

type FakeResponse struct {
	Body   string
	Status int
	Header http.Header
	Err    error
}

// FakeTransport never performs network I/O. Missing URLs return 404, including
// robots.txt. It uses the same normalized URL identities as MemoryQueue.
type FakeTransport map[string]FakeResponse

func (f FakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	response, ok := f[req.URL.String()]
	if !ok {
		for u, r := range f {
			if URLKey(u) == URLKey(req.URL.String()) {
				response = r
				ok = true
				break
			}
		}
	}
	if !ok {
		response.Status = 404
	}
	if response.Err != nil {
		return nil, response.Err
	}
	if response.Status == 0 {
		response.Status = 200
	}
	header := response.Header.Clone()
	if header == nil {
		header = make(http.Header)
	}
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", "text/html")
	}
	return &http.Response{StatusCode: response.Status, Header: header, Body: io.NopCloser(strings.NewReader(response.Body)), Request: req}, nil
}
