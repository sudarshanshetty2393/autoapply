package source

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
	"golang.org/x/time/rate"
)

var (
	ErrRobotsDisallowed = errors.New("blocked by robots.txt")
	ErrNotFound         = errors.New("board not found")
)

const (
	robotsCacheTTL = 12 * time.Hour
	maxRobotsBytes = 512 << 10
)

type FetcherConfig struct {
	UserAgent         string
	Timeout           time.Duration
	HostRatePerSecond float64
	HostBurst         int
	MaxBodyBytes      int64
	RespectRobots     bool
	// BusyRetries: a site that answers 429/503 is asked again this many times, after its Retry-After
	// (or BusyWait when it gives none, capped at BusyMaxWait), and that host is slowed down.
	BusyRetries int
	BusyWait    time.Duration
	BusyMaxWait time.Duration
}

// Fetcher makes polite HTTP requests: one rate limiter per host (slowed further by
// a robots.txt Crawl-delay), robots.txt rules, a timeout and a body size cap.
type Fetcher struct {
	client *http.Client
	cfg    FetcherConfig

	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	robots   map[string]robotsEntry
}

type robotsEntry struct {
	group     *robotstxt.Group
	fetchedAt time.Time
}

func NewFetcher(cfg FetcherConfig) *Fetcher {
	return &Fetcher{
		client:   &http.Client{Timeout: cfg.Timeout},
		cfg:      cfg,
		limiters: map[string]*rate.Limiter{},
		robots:   map[string]robotsEntry{},
	}
}

// GetJSON fetches rawURL and decodes the JSON body into out.
func (f *Fetcher) GetJSON(ctx context.Context, rawURL string, out any) error {
	body, _, err := f.do(ctx, http.MethodGet, rawURL, "application/json", nil)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding %s: %w", rawURL, err)
	}

	return nil
}

// GetPage fetches an HTML page and returns its body and the final URL after redirects.
func (f *Fetcher) GetPage(ctx context.Context, rawURL string) ([]byte, string, error) {
	return f.get(ctx, rawURL, "text/html")
}

// PostJSON sends a JSON body (a job-board search that is read with POST, like Workday's) and decodes the reply.
// Same robots.txt check and per-site pacing as GetJSON.
func (f *Fetcher) PostJSON(ctx context.Context, rawURL string, in any, out any) error {
	payload, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("encoding request for %s: %w", rawURL, err)
	}

	body, _, err := f.do(ctx, http.MethodPost, rawURL, "application/json", payload)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding %s: %w", rawURL, err)
	}

	return nil
}

func (f *Fetcher) get(ctx context.Context, rawURL string, accept string) ([]byte, string, error) {
	return f.do(ctx, http.MethodGet, rawURL, accept, nil)
}

func (f *Fetcher) do(ctx context.Context, method string, rawURL string, accept string, payload []byte) ([]byte, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return nil, "", fmt.Errorf("invalid url %q", rawURL)
	}

	if f.cfg.RespectRobots {
		allowed, err := f.allowedByRobots(ctx, u)
		if err != nil {
			return nil, "", err
		}
		if !allowed {
			return nil, "", fmt.Errorf("%w: %s", ErrRobotsDisallowed, rawURL)
		}
	}

	for attempt := 0; ; attempt++ {
		body, finalURL, err := f.send(ctx, method, u, rawURL, accept, payload)

		var busy *busyError
		if !errors.As(err, &busy) || attempt >= f.cfg.BusyRetries {
			return body, finalURL, err
		}

		f.halveRate(u.Host)

		select {
		case <-ctx.Done():
			return nil, "", ctx.Err()
		case <-time.After(f.busyWait(busy.retryAfter)):
		}
	}
}

// busySlowdown: each busy answer halves the host's request rate.
const busySlowdown = 0.5

// busyError: the site said it is busy or we are too fast (429, 503).
type busyError struct {
	rawURL     string
	status     int
	retryAfter string
}

func (e *busyError) Error() string { return fmt.Sprintf("fetching %s: status %d", e.rawURL, e.status) }

// busyWait reads Retry-After (seconds or an HTTP date), else BusyWait; never longer than BusyMaxWait.
func (f *Fetcher) busyWait(retryAfter string) time.Duration {
	wait := f.cfg.BusyWait
	if secs, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && secs >= 0 {
		wait = time.Duration(secs) * time.Second
	} else if at, err := http.ParseTime(retryAfter); err == nil {
		wait = time.Until(at)
	}

	return min(max(wait, 0), f.cfg.BusyMaxWait)
}

// halveRate halves the host's request rate for the rest of this process.
func (f *Fetcher) halveRate(host string) {
	l := f.limiter(host)
	l.SetLimit(l.Limit() * busySlowdown)
	l.SetBurst(1)
}

func (f *Fetcher) send(
	ctx context.Context, method string, u *url.URL, rawURL string, accept string, payload []byte,
) ([]byte, string, error) {
	if err := f.limiter(u.Host).Wait(ctx); err != nil {
		return nil, "", err
	}

	var reqBody io.Reader = http.NoBody
	if payload != nil {
		reqBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, reqBody)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", f.cfg.UserAgent)
	req.Header.Set("Accept", accept)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("fetching %s: %w", rawURL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, "", fmt.Errorf("%w: %s", ErrNotFound, rawURL)
	}

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		return nil, "", &busyError{rawURL: rawURL, status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("fetching %s: status %d", rawURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, f.cfg.MaxBodyBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("reading %s: %w", rawURL, err)
	}

	if int64(len(body)) > f.cfg.MaxBodyBytes {
		return nil, "", fmt.Errorf("response from %s is larger than %d bytes", rawURL, f.cfg.MaxBodyBytes)
	}

	return body, resp.Request.URL.String(), nil
}

func (f *Fetcher) limiter(host string) *rate.Limiter {
	f.mu.Lock()
	defer f.mu.Unlock()

	l, ok := f.limiters[host]
	if !ok {
		l = rate.NewLimiter(rate.Limit(f.cfg.HostRatePerSecond), f.cfg.HostBurst)
		f.limiters[host] = l
	}

	return l
}

// allowedByRobots checks (and caches) the host's robots.txt for our user agent.
func (f *Fetcher) allowedByRobots(ctx context.Context, u *url.URL) (bool, error) {
	f.mu.Lock()
	entry, ok := f.robots[u.Host]
	f.mu.Unlock()

	if !ok || time.Since(entry.fetchedAt) > robotsCacheTTL {
		group, err := f.fetchRobots(ctx, u)
		if err != nil {
			return false, err
		}

		entry = robotsEntry{group: group, fetchedAt: time.Now()}

		f.mu.Lock()
		f.robots[u.Host] = entry
		f.mu.Unlock()

		if group != nil && group.CrawlDelay > 0 {
			f.slowDown(u.Host, group.CrawlDelay)
		}
	}

	if entry.group == nil {
		return true, nil
	}

	return entry.group.Test(u.EscapedPath()), nil
}

func (f *Fetcher) fetchRobots(ctx context.Context, u *url.URL) (*robotstxt.Group, error) {
	robotsURL := u.Scheme + "://" + u.Host + "/robots.txt"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", f.cfg.UserAgent)

	resp, err := f.client.Do(req)
	if err != nil {
		// robots.txt unreachable: treat like Google does for network errors, try again later
		return nil, fmt.Errorf("fetching %s: %w", robotsURL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxRobotsBytes))

	data, err := robotstxt.FromStatusAndBytes(resp.StatusCode, body)
	if err != nil {
		return nil, nil //nolint:nilerr // unexpected status: no rules
	}

	return data.FindGroup(f.cfg.UserAgent), nil
}

// slowDown lowers the host's rate to honour a Crawl-delay.
func (f *Fetcher) slowDown(host string, delay time.Duration) {
	limiter := f.limiter(host)
	maxRate := rate.Every(delay)

	if limiter.Limit() > maxRate {
		limiter.SetLimit(maxRate)
		limiter.SetBurst(1)
	}
}
