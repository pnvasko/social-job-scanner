package providers

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/zap/zapcore"
	"socialScanner/internal/common"
)

// stubLifecycle is a minimal fx.Lifecycle that records appended hooks so tests
// can drive OnStart/OnStop without pulling in the (un-vendored) fxtest package.
type stubLifecycle struct{ hooks []fx.Hook }

func (l *stubLifecycle) Append(h fx.Hook) { l.hooks = append(l.hooks, h) }

func (l *stubLifecycle) start(t *testing.T) {
	t.Helper()
	for _, h := range l.hooks {
		if h.OnStart != nil {
			require.NoError(t, h.OnStart(context.Background()))
		}
	}
}

func (l *stubLifecycle) stop(t *testing.T) {
	t.Helper()
	for i := len(l.hooks) - 1; i >= 0; i-- {
		if h := l.hooks[i]; h.OnStop != nil {
			require.NoError(t, h.OnStop(context.Background()))
		}
	}
}

// newTestSessions builds a started BrowserSessions backed by a lazy chromedp
// parent context. chromedp.NewContext does not launch Chrome until the first
// action runs, so Open/Get/Close/List/reap are all exercisable without a real
// browser.
func newTestSessions(t *testing.T) *BrowserSessions {
	t.Helper()

	logger, err := common.NewLogger(zapcore.ErrorLevel)
	require.NoError(t, err)

	lc := &stubLifecycle{}
	chrome := &RemoteChrome{Ctx: context.Background()}
	bs := NewBrowserSessions(lc, chrome, logger)

	lc.start(t)
	t.Cleanup(func() { lc.stop(t) })
	return bs
}

func TestBrowserSessions_OpenGetClose(t *testing.T) {
	bs := newTestSessions(t)

	s, err := bs.Open("https://example.com/feed")
	require.NoError(t, err)
	require.NotEmpty(t, s.ID)
	require.Equal(t, "https://example.com/feed", s.URL)

	got, err := bs.Get(s.ID)
	require.NoError(t, err)
	require.Same(t, s, got)

	list := bs.List()
	require.Len(t, list, 1)
	require.Equal(t, s.ID, list[0].ID)
	require.Equal(t, "https://example.com/feed", list[0].URL)

	require.NoError(t, bs.Close(s.ID))

	_, err = bs.Get(s.ID)
	require.Error(t, err)
	require.Empty(t, bs.List())

	// Closing an already-closed session is an error, not a panic.
	require.Error(t, bs.Close(s.ID))
}

func TestBrowserSessions_GetUnknown(t *testing.T) {
	bs := newTestSessions(t)

	_, err := bs.Get("does-not-exist")
	require.Error(t, err)
}

func TestBrowserSessions_MaxOpen(t *testing.T) {
	bs := newTestSessions(t)

	for i := 0; i < maxOpenSessions; i++ {
		_, err := bs.Open("https://example.com")
		require.NoError(t, err)
	}
	require.Len(t, bs.List(), maxOpenSessions)

	// One past the cap is rejected.
	_, err := bs.Open("https://example.com")
	require.Error(t, err)

	// Freeing a slot lets a new page open again.
	first := bs.List()[0].ID
	require.NoError(t, bs.Close(first))
	_, err = bs.Open("https://example.com")
	require.NoError(t, err)
}

func TestBrowserSessions_ReapIdle(t *testing.T) {
	bs := newTestSessions(t)

	fresh, err := bs.Open("https://fresh.example")
	require.NoError(t, err)
	stale, err := bs.Open("https://stale.example")
	require.NoError(t, err)

	// Backdate the stale session past the idle TTL.
	stale.mu.Lock()
	stale.lastUsed = time.Now().Add(-sessionIdleTTL - time.Minute)
	stale.mu.Unlock()

	bs.reapIdle()

	_, err = bs.Get(stale.ID)
	require.Error(t, err, "stale session should have been reaped")
	_, err = bs.Get(fresh.ID)
	require.NoError(t, err, "fresh session must survive reaping")
}

func TestBrowserSessions_CloseAll(t *testing.T) {
	bs := newTestSessions(t)

	for i := 0; i < 3; i++ {
		_, err := bs.Open("https://example.com")
		require.NoError(t, err)
	}
	require.Len(t, bs.List(), 3)

	bs.CloseAll()
	require.Empty(t, bs.List())

	// CloseAll is idempotent (done channel already closed).
	require.NotPanics(t, bs.CloseAll)
}

// TestBrowserSessions_ConcurrentAccess exercises the manager under -race: many
// goroutines opening, listing and closing simultaneously must not race or panic.
func TestBrowserSessions_ConcurrentAccess(t *testing.T) {
	bs := newTestSessions(t)

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := bs.Open("https://example.com")
			if err != nil {
				// Hitting the cap concurrently is expected; just bail.
				return
			}
			_ = bs.List()
			_, _ = bs.Get(s.ID)
			_ = bs.Close(s.ID)
		}()
	}
	wg.Wait()

	require.Empty(t, bs.List())
}
