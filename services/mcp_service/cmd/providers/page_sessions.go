package providers

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/gofrs/uuid"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"socialScanner/internal/common"
)

const (
	// sessionIdleTTL is how long a page may sit unused before the reaper
	// closes it. The agent is expected to call close_page explicitly; this is
	// only a safety net against leaked tabs.
	sessionIdleTTL = 15 * time.Minute
	// sessionReapInterval is how often the reaper scans for idle sessions.
	sessionReapInterval = time.Minute
	// maxOpenSessions caps the number of simultaneously open tabs.
	maxOpenSessions = 16
)

// PageSession is a single long-lived browser tab kept open across multiple
// tool calls. Its context is parented to the browser (not to any request), so
// it survives until Close is called or the idle TTL elapses.
type PageSession struct {
	ID  string
	URL string

	mu     sync.Mutex // serializes actions run against this tab
	ctx    context.Context
	cancel context.CancelFunc

	createdAt time.Time
	lastUsed  time.Time
}

// Do runs the given chromedp actions against this session's tab.
//
// The action context is derived from the session (long-lived) context with a
// per-call timeout, so a timeout or a cancelled request aborts only this batch
// of actions — never the tab itself. Values from reqCtx (trace/span, logger)
// are layered in for observability.
func (s *PageSession) Do(reqCtx context.Context, timeout time.Duration, actions ...chromedp.Action) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	actx, acancel := context.WithTimeout(s.ctx, timeout)
	defer acancel()
	// Abort the action if the caller's request is cancelled, without tearing
	// down the tab.
	stop := context.AfterFunc(reqCtx, acancel)
	defer stop()

	err := chromedp.Run(valueFallback{Context: actx, values: reqCtx}, actions...)
	s.lastUsed = time.Now()
	return err
}

// SessionInfo is a serializable snapshot of an open page.
type SessionInfo struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	LastUsed  time.Time `json:"last_used"`
}

// BrowserSessions manages the set of long-lived browser tabs. It is a singleton
// provider shared by all browser tools.
type BrowserSessions struct {
	chrome *RemoteChrome
	logger *common.Logger

	mu       sync.Mutex
	sessions map[string]*PageSession
	done     chan struct{}
}

func NewBrowserSessions(lc fx.Lifecycle, chrome *RemoteChrome, logger *common.Logger) *BrowserSessions {
	bs := &BrowserSessions{
		chrome:   chrome,
		logger:   logger,
		sessions: make(map[string]*PageSession),
		done:     make(chan struct{}),
	}

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go bs.reap()
			return nil
		},
		OnStop: func(context.Context) error {
			bs.CloseAll()
			return nil
		},
	})

	return bs
}

// Open allocates a new tab and registers it as a session. The tab is created
// lazily by chromedp on the first action; callers typically follow Open with a
// navigation in the same flow. rawURL is recorded for reporting only.
func (bs *BrowserSessions) Open(rawURL string) (*PageSession, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()

	if len(bs.sessions) >= maxOpenSessions {
		return nil, fmt.Errorf("too many open pages (%d); close one with close_page", maxOpenSessions)
	}

	id, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}

	tabCtx, tabCancel := chromedp.NewContext(bs.chrome.Ctx)
	now := time.Now()
	s := &PageSession{
		ID:        id.String(),
		URL:       rawURL,
		ctx:       tabCtx,
		cancel:    tabCancel,
		createdAt: now,
		lastUsed:  now,
	}
	bs.sessions[s.ID] = s
	return s, nil
}

// Get returns the session for id, or an error if it is unknown/closed.
func (bs *BrowserSessions) Get(id string) (*PageSession, error) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	s, ok := bs.sessions[id]
	if !ok {
		return nil, fmt.Errorf("unknown or closed page session: %s", id)
	}
	return s, nil
}

// Close tears down the tab for id and removes the session.
func (bs *BrowserSessions) Close(id string) error {
	bs.mu.Lock()
	s, ok := bs.sessions[id]
	if ok {
		delete(bs.sessions, id)
	}
	bs.mu.Unlock()
	if !ok {
		return fmt.Errorf("unknown or closed page session: %s", id)
	}
	s.cancel()
	return nil
}

// List returns a snapshot of all open sessions.
func (bs *BrowserSessions) List() []SessionInfo {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	out := make([]SessionInfo, 0, len(bs.sessions))
	for _, s := range bs.sessions {
		out = append(out, SessionInfo{
			ID:        s.ID,
			URL:       s.URL,
			CreatedAt: s.createdAt,
			LastUsed:  s.lastUsed,
		})
	}
	return out
}

// CloseAll tears down every open tab and stops the reaper.
func (bs *BrowserSessions) CloseAll() {
	select {
	case <-bs.done:
	default:
		close(bs.done)
	}
	bs.mu.Lock()
	sessions := bs.sessions
	bs.sessions = make(map[string]*PageSession)
	bs.mu.Unlock()
	for _, s := range sessions {
		s.cancel()
	}
}

func (bs *BrowserSessions) reap() {
	ticker := time.NewTicker(sessionReapInterval)
	defer ticker.Stop()
	for {
		select {
		case <-bs.done:
			return
		case <-ticker.C:
			bs.reapIdle()
		}
	}
}

func (bs *BrowserSessions) reapIdle() {
	cutoff := time.Now().Add(-sessionIdleTTL)
	bs.mu.Lock()
	var expired []*PageSession
	for id, s := range bs.sessions {
		s.mu.Lock()
		idle := s.lastUsed.Before(cutoff)
		s.mu.Unlock()
		if idle {
			expired = append(expired, s)
			delete(bs.sessions, id)
		}
	}
	bs.mu.Unlock()
	for _, s := range expired {
		bs.logger.Ctx(context.Background()).Info("reaping idle page session",
			zap.String("session_id", s.ID), zap.String("url", s.URL))
		s.cancel()
	}
}

// valueFallback gives action contexts the lifetime (Deadline/Done/Err) of one
// context while still resolving Value lookups (trace span, logger) from a
// second one.
type valueFallback struct {
	context.Context
	values context.Context
}

func (c valueFallback) Value(key any) any {
	if v := c.Context.Value(key); v != nil {
		return v
	}
	return c.values.Value(key)
}
