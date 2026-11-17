package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCrawlDeduplicatesSeedsAndCanonicalPages(t *testing.T) {
	var mu sync.Mutex
	counts := map[string]int{}

	seeds := []string{
		"https://developers.weixin.qq.com/miniprogram/dev/server/API/",
		"https://developers.weixin.qq.com/miniprogram/dev/server/API/intro",
	}
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			u := req.URL.String()
			mu.Lock()
			counts[u]++
			mu.Unlock()

			var html string
			switch u {
			case "https://developers.weixin.qq.com/miniprogram/dev/server/API/":
				html = wrapDoc(`<h1>API</h1>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/">self</a>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/intro">intro</a>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/page1">page1</a>`)
			case "https://developers.weixin.qq.com/miniprogram/dev/server/API/intro":
				html = wrapDoc(`<h1>Intro</h1>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/intro.html">intro-canon</a>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/page1.html">page1-canon</a>`)
			case "https://developers.weixin.qq.com/miniprogram/dev/server/API/page1.html":
				html = wrapDoc(`<h1>Page 1</h1>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/">back-to-seed</a>
<a href="https://developers.weixin.qq.com/miniprogram/dev/server/API/intro.html">back-to-intro</a>`)
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("not found")),
					Request:    req,
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(html)),
				Request:    req,
			}, nil
		}),
	}

	pages, fatal, skipped, err := crawlSeeds(t.Context(), client, 4, seeds, nil, nil)
	if err != nil {
		t.Fatalf("crawlSeeds: %v", err)
	}
	if len(fatal) > 0 || len(skipped) > 0 {
		t.Fatalf("unexpected failures: fatal=%v skipped=%v", fatal, skipped)
	}
	if len(pages) != 3 {
		t.Fatalf("len(pages) = %d, want 3", len(pages))
	}
	for urlStr, count := range counts {
		if count != 1 {
			t.Errorf("URL %s fetched %d times, want 1", urlStr, count)
		}
	}
}

type trackingReadCloser struct {
	io.Reader
	closed bool
}

func (c *trackingReadCloser) Close() error {
	c.closed = true
	return nil
}

func TestFetchDrainsAndClosesNon200Bodies(t *testing.T) {
	body := &trackingReadCloser{Reader: strings.NewReader(strings.Repeat("x", 8192))}
	client := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Header:     make(http.Header),
				Body:       body,
				Request:    req,
			}, nil
		}),
	}
	_, _, err := fetch(t.Context(), client, "https://developers.weixin.qq.com/miniprogram/dev/server/API/missing.html")
	if !errors.Is(err, errNotFound) {
		t.Fatalf("err = %v, want errNotFound", err)
	}
	if !body.closed {
		t.Error("expected non-200 response body to be closed")
	}
	rem, _ := io.ReadAll(body.Reader)
	if len(rem) != 4096 {
		t.Errorf("remaining unread bytes = %d, want 4096 after 4096-byte bounded drain", len(rem))
	}
}
