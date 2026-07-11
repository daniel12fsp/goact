package calendar

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// httpRequestTimeout caps a single ICS fetch. Calendars can be large over slow
// links, but a hung connection must not pin the sync goroutine indefinitely.
const httpRequestTimeout = 20 * time.Second

// HTTPFetcher implements Fetcher over net/http with conditional requests
// (ETag / Last-Modified). A 304 returns the last known body unchanged.
//
// This is the production Fetcher; it lives next to the Fetcher interface so the
// calendar package is self-contained. Logic stays deterministic and fake-testable
// through the Fetcher interface.
type HTTPFetcher struct {
	client *http.Client
	mu     sync.Mutex
	cache  map[string]fetchCache
}

type fetchCache struct {
	etag         string
	lastModified string
	body         []byte
}

// NewHTTPFetcher creates a production HTTP Fetcher.
func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{
		client: &http.Client{Timeout: httpRequestTimeout},
		cache:  make(map[string]fetchCache),
	}
}

// SeedCache pre-populates the cache entry for url so that a subsequent 304
// returns the given body. Used after restart to restore persisted ETags.
func (f *HTTPFetcher) SeedCache(url, etag string, body []byte) {
	if etag == "" {
		return
	}
	f.mu.Lock()
	f.cache[url] = fetchCache{etag: etag, body: body}
	f.mu.Unlock()
}

// ETags returns the current ETag for every cached URL, keyed by URL.
func (f *HTTPFetcher) ETags() map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]string, len(f.cache))
	for url, c := range f.cache {
		if c.etag != "" {
			out[url] = c.etag
		}
	}
	return out
}

func serializeResponseHeaders(h http.Header) string {
	if len(h) == 0 {
		return ""
	}
	var b strings.Builder
	for key, vals := range h {
		for _, v := range vals {
			if b.Len() > 0 {
				b.WriteByte(';')
			}
			b.WriteString(key)
			b.WriteByte('=')
			// sanitize: newlines and semicolons in values would break log format
			v = strings.ReplaceAll(v, "\n", " ")
			v = strings.ReplaceAll(v, "\r", " ")
			v = strings.ReplaceAll(v, ";", ",")
			b.WriteString(v)
		}
	}
	return b.String()
}

// Fetch retrieves the raw ICS bytes for url with conditional request headers.
func (f *HTTPFetcher) Fetch(url string) (FetchResponse, error) {
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return FetchResponse{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "text/calendar, application/calendar, */*")

	f.mu.Lock()
	c := f.cache[url]
	f.mu.Unlock()
	if c.etag != "" {
		req.Header.Set("If-None-Match", c.etag)
	}
	if c.lastModified != "" {
		req.Header.Set("If-Modified-Since", c.lastModified)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return FetchResponse{}, fmt.Errorf("http get: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			fmt.Fprintf(os.Stderr, "bar: calendar fetch response close: %v\n", cerr)
		}
	}()

	headers := serializeResponseHeaders(resp.Header)
	etag := resp.Header.Get("ETag")
	if resp.StatusCode == http.StatusNotModified {
		return FetchResponse{Body: c.body, Status: resp.StatusCode, ETag: etag, Headers: headers}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if rerr != nil {
			body = nil
		}
		return FetchResponse{Body: body, Status: resp.StatusCode, ETag: etag, Headers: headers}, fmt.Errorf("http status %d for %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return FetchResponse{Status: resp.StatusCode, ETag: etag, Headers: headers}, fmt.Errorf("read body: %w", err)
	}
	lm := resp.Header.Get("Last-Modified")
	if etag != "" || lm != "" {
		f.mu.Lock()
		f.cache[url] = fetchCache{etag: etag, lastModified: lm, body: body}
		f.mu.Unlock()
	}
	return FetchResponse{Body: body, Status: resp.StatusCode, ETag: etag, Headers: headers}, nil
}
