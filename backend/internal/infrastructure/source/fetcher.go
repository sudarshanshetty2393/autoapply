package source

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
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
	// ErrChallenged: the site answers our crawler with a "prove you are human" check. That is a refusal, not a rate
	// limit: it isn't retried or worked around, only looked at again much later.
	ErrChallenged = errors.New("the site only lets people in, not crawlers")
	// ErrNoTime: the crawl's time is nearly up, so the next request wasn't sent.
	ErrNoTime = errors.New("no time left for this crawl")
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
	// BusyMinRate: busy answers never slow a host below this many requests per second; BusyRecover: a host with
	// no busy answer for this long goes back to its normal rate.
	BusyMinRate float64
	BusyRecover time.Duration
	// DetailReserve: a crawl stops reading job pages when less than this is left before its deadline, so it can
	// save what it read; the rest come in on the next crawl.
	DetailReserve time.Duration
	// SharedPaceDomains: every host under one of these domains shares one pace at SharedRatePerSecond. Workday
	// limits requests per visitor across all its companies' sites, so paced per site we looked like many
	// visitors at once and were answered 429.
	SharedPaceDomains   []string
	SharedRatePerSecond float64
}

// Fetcher makes polite HTTP requests: one rate limiter per host (slowed further by
// a robots.txt Crawl-delay), robots.txt rules, a timeout and a body size cap.
type Fetcher struct {
	client *http.Client
	cfg    FetcherConfig

	mu     sync.Mutex
	paces  map[string]*hostPace
	robots map[string]robotsEntry
}

// hostPace is one host's (or one shared domain's) rate limiter and the normal rate it returns to after busy
// answers slowed it.
type hostPace struct {
	limiter  *rate.Limiter
	rate     rate.Limit // normal rate: HostRatePerSecond, lowered by a robots.txt Crawl-delay
	burst    int
	slowedAt time.Time // last busy answer; zero when the host runs at its normal rate
}

type robotsEntry struct {
	group     *robotstxt.Group
	fetchedAt time.Time
}

func NewFetcher(cfg FetcherConfig) *Fetcher {
	return &Fetcher{
		client: &http.Client{Timeout: cfg.Timeout},
		cfg:    cfg,
		paces:  map[string]*hostPace{},
		robots: map[string]robotsEntry{},
	}
}

// GetJSON fetches rawURL and decodes the JSON body into out.
func (f *Fetcher) GetJSON(ctx context.Context, rawURL string, out any) error {
	body, _, err := f.do(ctx, http.MethodGet, rawURL, "application/json", nil)
	if err != nil {
		return err
	}

	return decodeJSON(rawURL, body, out)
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

	return decodeJSON(rawURL, body, out)
}

// utf8BOM: some sites start their replies with a byte order mark, which the JSON decoder rejects.
var utf8BOM = []byte("\xef\xbb\xbf")

// decodeJSON decodes a job-board reply. A web page where data was expected means the board is gone, e.g. a Keka
// tenant that left answers with its "tenant not found" page.
func decodeJSON(rawURL string, body []byte, out any) error {
	body = bytes.TrimPrefix(body, utf8BOM)

	if trimmed := bytes.TrimSpace(body); len(trimmed) > 0 && trimmed[0] == '<' {
		return fmt.Errorf("%w: %s answered with a web page, not job data", ErrNotFound, rawURL)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding %s: %w", rawURL, err)
	}

	return nil
}

// HasTimeForDetails reports whether ctx leaves more than DetailReserve before its deadline; incremental boards
// read no more job pages once it is false.
func (f *Fetcher) HasTimeForDetails(ctx context.Context) bool {
	deadline, ok := ctx.Deadline()
	return !ok || time.Until(deadline) > f.cfg.DetailReserve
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

		f.halveRate(f.paceKey(u.Host))

		// a wait that would use up the crawl's time ends it now, while what was read can still be saved
		wait := f.busyWait(busy.retryAfter)
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline)-wait < f.cfg.DetailReserve {
			return nil, "", err
		}

		select {
		case <-ctx.Done():
			return nil, "", ctx.Err()
		case <-time.After(wait):
		}
	}
}

// busySlowdown: each busy answer halves the host's request rate, down to BusyMinRate.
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

// StopsCrawl reports whether err means this crawl should ask the site for nothing more: it is busy, wants people only,
// or the time is up. What was read until then can be kept.
func (f *Fetcher) StopsCrawl(ctx context.Context, err error) bool {
	return IsBusy(err) || errors.Is(err, ErrChallenged) || errors.Is(err, ErrNoTime) || !f.HasTimeForDetails(ctx)
}

// IsBusy reports whether err is a site saying it is busy or that we are too fast (429, 503) after the retries.
func IsBusy(err error) bool {
	var busy *busyError
	return errors.As(err, &busy)
}

// paceKey is what a host is paced by: the shared domain it belongs to, else the host itself.
func (f *Fetcher) paceKey(host string) string {
	name := strings.ToLower(host)
	if h, _, err := net.SplitHostPort(name); err == nil {
		name = h
	}

	for _, d := range f.cfg.SharedPaceDomains {
		if name == d || strings.HasSuffix(name, "."+d) {
			return d
		}
	}

	return host
}

// halveRate halves the pace's request rate, never below BusyMinRate; it recovers after BusyRecover without a busy answer.
func (f *Fetcher) halveRate(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	p := f.pace(key)
	p.limiter.SetLimit(min(max(p.limiter.Limit()*busySlowdown, rate.Limit(f.cfg.BusyMinRate)), p.rate))
	p.limiter.SetBurst(1)
	p.slowedAt = time.Now()
}

func (f *Fetcher) send(
	ctx context.Context, method string, u *url.URL, rawURL string, accept string, payload []byte,
) ([]byte, string, error) {
	if err := f.limiter(f.paceKey(u.Host)).Wait(ctx); err != nil {
		if ctx.Err() == nil { // its turn would come after the deadline
			return nil, "", fmt.Errorf("%w: %s", ErrNoTime, rawURL)
		}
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

	if strings.EqualFold(resp.Header.Get("Cf-Mitigated"), "challenge") {
		return nil, "", fmt.Errorf("%w: %s", ErrChallenged, rawURL)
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

func (f *Fetcher) limiter(key string) *rate.Limiter {
	f.mu.Lock()
	defer f.mu.Unlock()

	p := f.pace(key)

	if !p.slowedAt.IsZero() && time.Since(p.slowedAt) > f.cfg.BusyRecover {
		p.limiter.SetLimit(p.rate)
		p.limiter.SetBurst(p.burst)
		p.slowedAt = time.Time{}
	}

	return p.limiter
}

// pace returns the pace for a host or shared domain, creating it at its normal rate; f.mu must be held.
func (f *Fetcher) pace(key string) *hostPace {
	p, ok := f.paces[key]
	if !ok {
		perSecond, burst := f.cfg.HostRatePerSecond, f.cfg.HostBurst
		if slices.Contains(f.cfg.SharedPaceDomains, key) && f.cfg.SharedRatePerSecond > 0 {
			perSecond, burst = f.cfg.SharedRatePerSecond, 1
		}
		p = &hostPace{limiter: rate.NewLimiter(rate.Limit(perSecond), burst), rate: rate.Limit(perSecond), burst: burst}
		f.paces[key] = p
	}

	return p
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

	// a site too busy to show its rules hasn't allowed anything: leave it alone for now
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		return nil, &busyError{rawURL: robotsURL, status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxRobotsBytes))

	data, err := robotstxt.FromStatusAndBytes(resp.StatusCode, body)
	if err != nil {
		return nil, nil //nolint:nilerr // unexpected status: no rules
	}

	return data.FindGroup(f.cfg.UserAgent), nil
}

// slowDown lowers the host's normal rate (its shared domain's, when it has one) to honour a Crawl-delay.
func (f *Fetcher) slowDown(host string, delay time.Duration) {
	key := f.paceKey(host)

	f.mu.Lock()
	defer f.mu.Unlock()

	p := f.pace(key)
	maxRate := rate.Every(delay)

	if p.rate > maxRate {
		p.rate, p.burst = maxRate, 1
	}

	if p.limiter.Limit() > maxRate {
		p.limiter.SetLimit(maxRate)
		p.limiter.SetBurst(1)
	}
}
