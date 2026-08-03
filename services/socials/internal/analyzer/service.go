package analyzer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/config"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"go.opentelemetry.io/otel/trace"
)

type Status int8

const (
	NA Status = iota
	STOPPED
	IDLE
	FAILURE
)

type Analyzer struct {
	ctx        context.Context
	cancel     context.CancelFunc
	config     *config.TelegramServiceConfig
	execCmd    *exec.Cmd
	tempDir    string
	socketPath string

	cmd      chan *Command
	isStatus Status

	done    chan struct{}
	waitMu  sync.Mutex
	waitErr error

	closeOnce sync.Once
	closeErr  error

	client    *http.Client
	openAiCli *openai.Client

	// candidateProfile is the JSON profile substituted into the final-stage
	// prompt, loaded from the data directory at startup.
	candidateProfile string

	tracer trace.Tracer
	logger *common.Logger
}

func NewAnalyzer(ctx context.Context, cfg *config.TelegramServiceConfig, cmd chan *Command, tracer trace.Tracer, logger *common.Logger) (*Analyzer, error) {
	a := &Analyzer{
		config:     cfg,
		socketPath: cfg.RunSocketPath,
		cmd:        cmd,
		isStatus:   STOPPED,
		done:       make(chan struct{}),
		tracer:     tracer,
		logger:     logger,
	}
	a.ctx, a.cancel = context.WithCancel(ctx)
	a.openAiCli = new(openai.NewClient(
		option.WithAPIKey(cfg.OpenAiApiKey),
	))

	profile, err := loadCandidateProfile(cfg.DataPath)
	if err != nil {
		return nil, err
	}
	a.candidateProfile = profile

	return a, nil
}

func (a *Analyzer) Run() error {
	a.logger.Sugar().Info("analyzer start...")

	if err := a.startLlama(); err != nil {
		return err
	}

	if err := a.execCmd.Start(); err != nil {
		_ = os.RemoveAll(a.tempDir)
		return fmt.Errorf("start llama-server: %w", err)
	}
	go func() {
		err := a.execCmd.Wait()

		a.waitMu.Lock()
		a.waitErr = err
		a.waitMu.Unlock()

		close(a.done)
	}()

	if err := a.waitReady(a.ctx); err != nil {
		a.isStatus = FAILURE

		closeCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_ = a.Shutdown(closeCtx)

		return err
	}

	a.isStatus = IDLE
	a.logger.Debug("analyzer ready...")

	go a.processing()

	<-a.ctx.Done()

	return nil
}

func (a *Analyzer) startLlama() error {
	var err error
	a.tempDir, err = os.MkdirTemp("", "llama-server-*")
	if err != nil {
		return fmt.Errorf("create llama temp directory: %w", err)
	}
	a.socketPath = filepath.Join(a.tempDir, "llama.sock")

	// more threads than physical cores makes llama.cpp workers thrash;
	// assume 2 logical cpus per core
	threads := max(runtime.NumCPU()/2, 1)

	// CPU. llama-server binds a unix socket when --host ends with .sock
	var args []string

	if a.config.GPULayers == 0 {
		args = []string{
			"-m", a.config.LlamaModelPath,
			"--alias", "qwen",
			"--host", a.socketPath,
			"-ngl", "0",
			"-t", strconv.Itoa(threads),
			"-tb", strconv.Itoa(threads),
			"-c", "4096",
			"-np", "1",
			"--reasoning-format", "none",
			"--reasoning-budget", "0",
			// qwen3-family templates only disable thinking via this kwarg;
			// --reasoning-budget alone does not stop the <think> block
			"--chat-template-kwargs", `{"enable_thinking":false}`,
		}
		a.logger.Ctx(a.ctx).Sugar().Infof("local model start on CPU.")
	} else {
		// GPU
		args = []string{
			"-m", a.config.LlamaModelPath,
			"--alias", "qwen",
			"--host", a.socketPath,

			// --- offload ---
			"-ngl", strconv.Itoa(a.config.GPULayers), // 99 on the 3060; 0 = pure CPU
			"-t", strconv.Itoa(threads),
			"-tb", strconv.Itoa(threads),

			// --- context ---
			"-c", "32768",
			"-np", "1",
			"--cache-reuse", "256", // prefix reuse across agent turns

			// --- template / reasoning ---
			// --jinja is mandatory: without it the GGUF's own template is not used,
			// --chat-template-kwargs is a no-op, and tool calls won't be parsed.
			"--jinja",
			"--reasoning-format", "none",
			"--reasoning-budget", "0",
			// Qwen3.5 Small (0.8B–9B) ships with thinking off by default,
			// but pin it explicitly — the medium/large variants default the other way.
			"--chat-template-kwargs", `{"enable_thinking":false}`,

			// --- sampling defaults (llama-server's defaults are wrong for Qwen3.5) ---
			"--temp", "0.7",
			"--top-p", "0.8",
			"--top-k", "20",
			"--min-p", "0.0",
			"--repeat-penalty", "1.0",
		}
		a.logger.Ctx(a.ctx).Sugar().Infof("local model start on GPU.")
	}

	if a.config.LlamaMMProjPath != "" {
		args = append(args, "--mmproj", a.config.LlamaMMProjPath) // vision; text-only without it
	}

	if a.config.GPULayers > 0 {
		args = append(args, "-fa", "on")
	}

	a.execCmd = exec.Command(a.config.LlamaServerPath, args...)
	a.client = newUnixHTTPClient(a.socketPath)

	return nil
}

func (a *Analyzer) processing() {
	for {
		select {
		case <-a.ctx.Done():
			return
		case cmd, ok := <-a.cmd:
			if !ok {
				a.logger.Ctx(a.ctx).Sugar().Errorf("error get cmd")
				continue
			}
			switch cmd.Action {
			case EstimateMessage:
				go a.handleEstimateMessage(cmd)
			case EstimateChannel:
				go a.EstimateChannel(cmd)
			case EstimateJobMatch:
				go a.EstimateJob(cmd)
			default:
				cmd.Reply(&Response{
					Id:    cmd.Id,
					Error: fmt.Errorf("unknown command action: %d", cmd.Action),
				})
			}
		}
	}
}

func (a *Analyzer) Client() *http.Client {
	return a.client
}

func (a *Analyzer) Shutdown(ctx context.Context) error {
	// a.cancel()

	a.closeOnce.Do(func() {
		defer func() {
			// client is nil when startLlama failed before building it.
			if a.client != nil {
				if transport, ok := a.client.Transport.(*http.Transport); ok {
					transport.CloseIdleConnections()
				}
			}

			if a.tempDir == "" {
				return
			}

			if err := os.RemoveAll(a.tempDir); err != nil {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf("remove llama temp directory: %w", err),
				)
			}
		}()

		// Nothing to signal if the process never started: execCmd is nil when
		// startLlama failed, and Process is nil when Start failed (a missing or
		// non-executable binary). In that case a.done was never closed either,
		// so the waits below would block until the shutdown timeout.
		if a.execCmd == nil || a.execCmd.Process == nil {
			return
		}

		select {
		case <-a.done:
			// Process already exited.

		default:
			err := a.execCmd.Process.Signal(syscall.SIGTERM)
			if err != nil && !errors.Is(err, os.ErrProcessDone) {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf("stop llama-server: %w", err),
				)
			}
		}

		select {
		case <-a.done:
			// Process terminated gracefully.

		case <-ctx.Done():
			// Grace period expired: force termination.
			err := a.execCmd.Process.Kill()
			if err != nil && !errors.Is(err, os.ErrProcessDone) {
				a.closeErr = errors.Join(
					a.closeErr,
					fmt.Errorf("kill llama-server: %w", err),
				)
			}

			// Wait for cmd.Wait() goroutine to reap the process.
			<-a.done
		}
	})

	return a.closeErr
}

func newUnixHTTPClient(socketPath string) *http.Client {
	transport := &http.Transport{
		DialContext: func(
			ctx context.Context,
			network string,
			address string,
		) (net.Conn, error) {
			dialer := net.Dialer{
				Timeout: 2 * time.Second,
			}

			return dialer.DialContext(ctx, "unix", socketPath)
		},
		MaxIdleConns:        2,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     30 * time.Second,
	}

	return &http.Client{
		Transport: transport,
	}
}

func (a *Analyzer) processError() error {
	a.waitMu.Lock()
	defer a.waitMu.Unlock()

	return a.waitErr
}

func (a *Analyzer) waitReady(ctx context.Context) error {
	ticker := time.NewTicker(1000 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf(
				"wait for llama-server: %w",
				ctx.Err(),
			)

		case <-a.done:
			return fmt.Errorf(
				"llama-server exited before becoming ready: %w",
				a.processError(),
			)

		case <-ticker.C:
			ready, err := a.health(ctx)
			if err != nil {
				// Connection errors are normal while the socket is
				// being created and the model is loading.
				continue
			}

			if ready {
				return nil
			}
		}
	}
}

func (a *Analyzer) health(ctx context.Context) (bool, error) {
	requestCtx, cancel := context.WithTimeout(
		ctx,
		500*time.Millisecond,
	)
	defer cancel()

	req, err := http.NewRequestWithContext(
		requestCtx,
		http.MethodGet,
		"http://llama/health",
		nil,
	)
	if err != nil {
		return false, fmt.Errorf("create health request: %w", err)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("request llama health: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil

	case http.StatusServiceUnavailable:
		// Model is still loading.
		return false, nil

	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))

		return false, fmt.Errorf(
			"llama health returned %s: %s",
			resp.Status,
			body,
		)
	}
}
