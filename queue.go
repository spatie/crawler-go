package crawler

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

type QueueCounts struct{ Found, Pending, Processed int }

// Queue is owned by one active crawl. Complete makes a claim terminal, Release
// returns it to pending. Storage errors stop Start and are returned to its caller.
type Queue interface {
	Add(CrawlURL) error
	Claim() (CrawlURL, bool, error)
	Complete(CrawlURL) error
	Release(CrawlURL) error
	Counts() (QueueCounts, error)
	Elapsed() (time.Duration, error)
	AddElapsed(time.Duration) error
}

type queueEntry struct {
	URL   CrawlURL
	State string
}

// MemoryQueue deduplicates URLs and supports JSON checkpoints. Do not share it
// between concurrent crawls. Save only after Start returns.
type MemoryQueue struct {
	entries   []queueEntry
	keys      map[string]int
	elapsed   time.Duration
	next      int
	processed int
}

func NewMemoryQueue() *MemoryQueue { return &MemoryQueue{keys: make(map[string]int)} }

// URLKey follows the PHP queue's normalization, preserving query order.
func URLKey(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	u.Scheme = strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (u.Scheme == "https" && port == "443") || (u.Scheme == "http" && port == "80") {
		port = ""
	}
	if port != "" {
		host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	u.Host = host
	u.User = nil
	u.Fragment = ""
	u.RawFragment = ""
	u.ForceQuery = false
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if path != "/" {
		path = strings.TrimRight(path, "/")
	}
	u.Path, _ = url.PathUnescape(path)
	u.RawPath = path
	return u.String()
}

func (q *MemoryQueue) Add(u CrawlURL) error {
	if q.keys == nil {
		q.keys = make(map[string]int)
	}
	k := URLKey(u.URL)
	if _, ok := q.keys[k]; ok {
		return nil
	}
	q.keys[k] = len(q.entries)
	q.entries = append(q.entries, queueEntry{u, "pending"})
	return nil
}
func (q *MemoryQueue) Claim() (CrawlURL, bool, error) {
	for q.next < len(q.entries) {
		i := q.next
		q.next++
		if q.entries[i].State == "pending" {
			q.entries[i].State = "active"
			return q.entries[i].URL, true, nil
		}
	}
	return CrawlURL{}, false, nil
}
func (q *MemoryQueue) set(u CrawlURL, state string) error {
	i, ok := q.keys[URLKey(u.URL)]
	if !ok || q.entries[i].State != "active" {
		return fmt.Errorf("URL %q is not claimed", u.URL)
	}
	q.entries[i].State = state
	if state == "processed" {
		q.processed++
	} else {
		q.next = min(q.next, i)
	}
	return nil
}
func (q *MemoryQueue) Complete(u CrawlURL) error { return q.set(u, "processed") }
func (q *MemoryQueue) Release(u CrawlURL) error  { return q.set(u, "pending") }
func (q *MemoryQueue) Counts() (QueueCounts, error) {
	return QueueCounts{Found: len(q.entries), Pending: len(q.entries) - q.processed, Processed: q.processed}, nil
}
func (q *MemoryQueue) Elapsed() (time.Duration, error)  { return q.elapsed, nil }
func (q *MemoryQueue) AddElapsed(d time.Duration) error { q.elapsed += d; return nil }
func (q *MemoryQueue) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Entries []queueEntry
		Elapsed time.Duration
	}{q.entries, q.elapsed})
}
func (q *MemoryQueue) UnmarshalJSON(b []byte) error {
	var s struct {
		Entries []queueEntry
		Elapsed time.Duration
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	next := NewMemoryQueue()
	next.elapsed = s.Elapsed
	for _, e := range s.Entries {
		if e.State != "pending" && e.State != "active" && e.State != "processed" {
			return fmt.Errorf("invalid queue state %q", e.State)
		}
		if err := next.Add(e.URL); err != nil {
			return err
		}
		if e.State == "processed" {
			i := next.keys[URLKey(e.URL.URL)]
			if next.entries[i].State != "processed" {
				next.entries[i].State = "processed"
				next.processed++
			}
		}
	}
	*q = *next
	return nil
}
