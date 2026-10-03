package browser

import (
	"context"
	"fmt"
	"sync"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// Pool hands out isolated browser pages, at most MaxPages at a time. Chrome starts on
// first use, so processes that never fill forms (the API) never launch it.
type Pool interface {
	// Acquire waits for a free slot and returns a fresh page in its own incognito context.
	// Call release when done; it closes the page and its cookies.
	Acquire(ctx context.Context) (*rod.Page, func(), error)
	Close()
}

type rodPool struct {
	cfg     config.BrowserConfig
	slots   chan struct{}
	mu      sync.Mutex
	browser *rod.Browser
}

func NewPool(cfg config.BrowserConfig) Pool {
	size := cfg.MaxPages
	if size < 1 {
		size = 1
	}

	return &rodPool{cfg: cfg, slots: make(chan struct{}, size)}
}

func (p *rodPool) Acquire(ctx context.Context) (*rod.Page, func(), error) {
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}

	freeSlot := func() { <-p.slots }

	browser, err := p.connect()
	if err != nil {
		freeSlot()
		return nil, nil, err
	}

	incognito, err := browser.Incognito()
	if err != nil {
		freeSlot()
		return nil, nil, fmt.Errorf("opening browser context: %w", err)
	}

	page, err := incognito.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		_ = incognito.Close()
		freeSlot()
		return nil, nil, fmt.Errorf("opening browser page: %w", err)
	}

	err = page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width: p.cfg.ViewportWidth, Height: p.cfg.ViewportHeight, DeviceScaleFactor: 1,
	})
	if err != nil {
		logger.GetLogger().WarnCtx(ctx, "setting browser viewport failed: %v", err)
	}

	release := func() {
		_ = page.Close()
		_ = incognito.Close()
		freeSlot()
	}

	// no deadline on the page itself: the form engine times each load and action (BROWSER_*TIMEOUTSECONDS)
	return page.Context(ctx), release, nil
}

func (p *rodPool) connect() (*rod.Browser, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.browser != nil {
		return p.browser, nil
	}

	l := launcher.New().Headless(p.cfg.Headless).NoSandbox(p.cfg.NoSandbox)

	bin := p.cfg.BinPath
	if bin == "" {
		if found, ok := launcher.LookPath(); ok {
			bin = found
		}
	}
	if bin != "" {
		l = l.Bin(bin)
	}

	controlURL, err := l.Launch()
	if err != nil {
		return nil, fmt.Errorf("starting chrome: %w", err)
	}

	browser := rod.New().ControlURL(controlURL)
	if err := browser.Connect(); err != nil {
		return nil, fmt.Errorf("connecting to chrome: %w", err)
	}

	logger.GetLogger().Infof("chrome started (%d pages max, headless %t)", cap(p.slots), p.cfg.Headless)
	p.browser = browser

	return browser, nil
}

func (p *rodPool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.browser != nil {
		_ = p.browser.Close()
		p.browser = nil
	}
}
