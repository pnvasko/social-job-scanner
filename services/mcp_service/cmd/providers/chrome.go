package providers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"socialScanner/internal/common"
	"socialScanner/mcp_service/internal/config"

	"github.com/chromedp/chromedp"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

const (
	chromeStartupTimeout = 15 * time.Second
	chromePollInterval   = 100 * time.Millisecond
)

type RemoteChrome struct {
	// Ctx is the chromedp context to pass to chromedp.Run.
	Ctx context.Context

	cancel context.CancelFunc
	cmd    *exec.Cmd
}

func NewRemoteChrome(lc fx.Lifecycle, ctx context.Context, cfg *config.MCPServiceConfig, logger *common.Logger) (*RemoteChrome, error) {
	profilePath := filepath.Join(cfg.DataPath, "profile")
	if _, err := os.Stat(profilePath); os.IsNotExist(err) {
		if err := os.MkdirAll(profilePath, os.ModePerm); err != nil {
			return nil, err
		}
	}

	cmd := exec.Command("google-chrome",
		fmt.Sprintf("--remote-debugging-port=%d", cfg.ChromePort()),
		fmt.Sprintf("--user-data-dir=%s", profilePath),
		"--no-first-run",
		"--no-default-browser-check",
	)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("can't start google-chrome [%s]", err.Error())
	}

	versionURL := fmt.Sprintf("http://%s/json/version", cfg.ChromeRemoteAddress())
	if err := waitChromeReady(ctx, versionURL, logger); err != nil {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		return nil, fmt.Errorf("can't connect to google-chrome [%s]", err.Error())
	}

	allocCtx, allocCancel := chromedp.NewRemoteAllocator(context.Background(), cfg.ChromeRemoteURL())
	printf := func(format string, v ...interface{}) {
		logger.Ctx(ctx).Debug(fmt.Sprintf(format, v...))
	}
	chromeCtx, chromeCancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(printf))

	rc := &RemoteChrome{
		Ctx: chromeCtx,
		cancel: func() {
			chromeCancel()
			allocCancel()
		},
		cmd: cmd,
	}

	lc.Append(fx.StopHook(func(shutdownCtx context.Context) error {
		rc.cancel()
		if cmd.Process != nil {
			if err := cmd.Process.Kill(); err != nil {
				logger.Ctx(shutdownCtx).Error("failed to kill google-chrome process", zap.Error(err))
			}
			_ = cmd.Wait()
		}
		return nil
	}))

	return rc, nil
}

// waitChromeReady polls the chrome DevTools /json/version endpoint until it
// answers with 200 OK or the startup timeout elapses.
func waitChromeReady(ctx context.Context, versionURL string, logger *common.Logger) error {
	deadline := time.Now().Add(chromeStartupTimeout)
	ticker := time.NewTicker(chromePollInterval)
	defer ticker.Stop()

	client := &http.Client{Timeout: time.Second}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("chrome debug endpoint %s not ready after %s", versionURL, chromeStartupTimeout)
		}
		logger.Ctx(ctx).Debug("waiting for chrome debug endpoint", zap.String("url", versionURL))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
