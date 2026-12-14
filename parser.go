package crawler

import (
	"bytes"
	"encoding/xml"
	"io"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Every relative link repeats the base URL, so the URLs of a page can take far
// more memory than the page itself. Links beyond this budget are skipped.
const maxURLBytesPerPage = 8 * 1024 * 1024

const maxLinkTextLength = 4000

// parseDocument parses a response body as HTML. HTML has no CDATA sections,
// so the escaped text inside them would become elements, such as links. In an
// XML document, recognized by its media type or its declaration, CDATA
// sections are therefore turned into the escaped text they stand for.
func parseDocument(b []byte, contentType string) (*goquery.Document, error) {
	if isXML(b, contentType) {
		b = escapeCDATA(b)
	}
	return goquery.NewDocumentFromReader(bytes.NewReader(b))
}

// isXML recognizes XML by its media type, apart from XHTML, which is often
// served for HTML parsers too, or by its declaration after a byte order mark
// or whitespace.
func isXML(b []byte, contentType string) bool {
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType == "application/xml" || mediaType == "text/xml" || (strings.HasSuffix(mediaType, "+xml") && mediaType != "application/xhtml+xml") {
		return true
	}
	return bytes.HasPrefix(bytes.TrimLeft(bytes.TrimPrefix(b, []byte("\xEF\xBB\xBF")), " \t\r\n"), []byte("<?xml"))
}

func escapeCDATA(b []byte) []byte {
	start, end := []byte("<![CDATA["), []byte("]]>")
	if !bytes.Contains(b, start) {
		return b
	}
	var out bytes.Buffer
	for {
		i := bytes.Index(b, start)
		if i < 0 {
			out.Write(b)
			return out.Bytes()
		}
		out.Write(b[:i])
		b = b[i+len(start):]
		j := bytes.Index(b, end)
		if j < 0 {
			j = len(b)
		}
		out.WriteString(html.EscapeString(string(b[:j])))
		b = b[min(len(b), j+len(end)):]
	}
}

type LinkParser struct {
	FollowNofollow bool
	ResourceTypes  []ResourceType
	// contentType is the Content-Type of the response, set by the crawler.
	contentType string
}

func (p LinkParser) ExtractURLs(body []byte, baseURL string) ([]ExtractedURL, error) {
	doc, err := parseDocument(body, p.contentType)
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	if href, ok := doc.Find("base[href]").First().Attr("href"); ok {
		if u, e := url.Parse(href); e == nil {
			base = base.ResolveReference(u)
		}
	}
	types := append([]ResourceType{Link}, p.ResourceTypes...)
	var out []ExtractedURL
	seen := make(map[string]bool)
	remaining := maxURLBytesPerPage
	for _, kind := range types {
		selector := map[ResourceType]string{
			Link:  "a[href], link[rel=next], link[rel=prev], link[hreflang]",
			Image: "img[src], img[data-src]", Script: "script[src], link[rel=modulepreload]",
			Stylesheet:     "link[rel=stylesheet], link[type='text/css'], link[as=style]",
			OpenGraphImage: "meta[property='og:image'], meta[property='twitter:image']",
		}[kind]
		if selector == "" {
			continue
		}
		doc.Find(selector).Each(func(_ int, s *goquery.Selection) {
			if kind == Link && !p.FollowNofollow && strings.Contains(s.AttrOr("rel", ""), "nofollow") {
				return
			}
			var raw, text string
			switch kind {
			case Link:
				raw, text = s.AttrOr("href", ""), linkText(s.Get(0))
			case Image:
				raw = s.AttrOr("src", "")
				if raw == "" {
					raw = s.AttrOr("data-src", "")
				}
			case Script:
				raw = s.AttrOr("src", "")
				if raw == "" {
					raw = s.AttrOr("href", "")
				}
			case Stylesheet:
				raw = s.AttrOr("href", "")
			case OpenGraphImage:
				raw = s.AttrOr("content", "")
			}
			if len(text) > maxLinkTextLength {
				text = text[:maxLinkTextLength]
				for !utf8.ValidString(text) {
					text = text[:len(text)-1]
				}
			}
			if raw == "" || remaining <= 0 {
				return
			}
			e := ExtractedURL{URL: raw, LinkText: text, ResourceType: kind}
			u, parseErr := url.Parse(strings.TrimSpace(raw))
			if parseErr != nil {
				e.MalformedReason = parseErr.Error()
			} else {
				u = base.ResolveReference(u)
				if u.Scheme != "http" && u.Scheme != "https" {
					return
				}
				if kind == Link && strings.Contains(u.EscapedPath(), "/tel:") {
					return
				}
				if u.Hostname() == "" {
					e.MalformedReason = "missing hostname"
				} else {
					u.Fragment = ""
					u.RawFragment = ""
					e.URL = u.String()
				}
			}
			remaining -= len(e.URL)
			key := e.URL + "|" + string(kind)
			if !seen[key] {
				seen[key] = true
				out = append(out, e)
			}
		})
	}
	return out, nil
}

// linkText collects the text of a link up to the length limit. The text of a
// nested link belongs to that link only, otherwise every link around it would
// keep its own copy of the same text.
func linkText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil && b.Len() < maxLinkTextLength; c = c.NextSibling {
			switch {
			case c.Type == html.TextNode:
				b.WriteString(c.Data)
			case c.Type == html.ElementNode && (c.Data == "a" || c.Data == "link"):
			default:
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}

type SitemapParser struct{}

func (SitemapParser) ExtractURLs(body []byte, _ string) ([]ExtractedURL, error) {
	d := xml.NewDecoder(bytes.NewReader(body))
	var out []ExtractedURL
	var parents []string
	seen := make(map[string]bool)
	for {
		t, err := d.Token()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := t.(type) {
		case xml.StartElement:
			if t.Name.Local == "loc" && len(parents) > 0 && (parents[len(parents)-1] == "url" || parents[len(parents)-1] == "sitemap") {
				var raw string
				if err := d.DecodeElement(&raw, &t); err != nil {
					return nil, err
				}
				raw = strings.TrimSpace(raw)
				if u, err := url.Parse(raw); err == nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https") && !seen[raw] {
					seen[raw] = true
					out = append(out, ExtractedURL{URL: raw, ResourceType: Link})
				}
			} else {
				parents = append(parents, t.Name.Local)
			}
		case xml.EndElement:
			if len(parents) > 0 {
				parents = parents[:len(parents)-1]
			}
		}
	}
}
