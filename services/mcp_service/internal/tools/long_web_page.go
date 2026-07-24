package tools

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	readability "github.com/go-shiori/go-readability"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/segmentio/encoding/json"
	"go.opentelemetry.io/otel/trace"
	"socialScanner/internal/common"
	"socialScanner/mcp_service/cmd/providers"
)

// LongWebPageTool exposes a session-oriented browser: pages are opened and kept
// alive across tool calls (for infinite scroll, websocket streams, multi-step
// interaction) until the agent closes them. It registers several MCP tools that
// all operate on a shared pool of long-lived tabs.
type LongWebPageTool struct {
	sessions *providers.BrowserSessions
	tracer   trace.Tracer
	logger   *common.Logger
}

func NewLongWebPageTool(
	sessions *providers.BrowserSessions,
	tracer trace.Tracer,
	logger *common.Logger,
) *LongWebPageTool {
	return &LongWebPageTool{
		sessions: sessions,
		tracer:   tracer,
		logger:   logger,
	}
}

func (tool *LongWebPageTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "open_page",
		Annotations: &mcp.ToolAnnotations{
			Title:         "Open a live web page",
			OpenWorldHint: new(true),
		},
		Description: Operations["open_page"].Description,
	}, tool.openPageHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name: "scroll_page",
		Annotations: &mcp.ToolAnnotations{
			Title:         "Scroll a live web page",
			OpenWorldHint: new(true),
		},
		Description: Operations["scroll_page"].Description,
	}, tool.scrollPageHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name: "read_page",
		Annotations: &mcp.ToolAnnotations{
			Title:         "Read a live web page",
			ReadOnlyHint:  true,
			OpenWorldHint: new(true),
		},
		Description: Operations["read_page"].Description,
	}, tool.readPageHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name: "act_page",
		Annotations: &mcp.ToolAnnotations{
			Title:         "Interact with a live web page",
			OpenWorldHint: new(true),
		},
		Description: Operations["act_page"].Description,
	}, tool.actPageHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name: "close_page",
		Annotations: &mcp.ToolAnnotations{
			Title: "Close a live web page",
		},
		Description: Operations["close_page"].Description,
	}, tool.closePageHandler)

	mcp.AddTool(server, &mcp.Tool{
		Name: "list_pages",
		Annotations: &mcp.ToolAnnotations{
			Title:        "List open live web pages",
			ReadOnlyHint: true,
		},
		Description: Operations["list_pages"].Description,
	}, tool.listPagesHandler)
}

// ---- open_page ----

type OpenPageRequestOptions struct {
	Url          *string        `json:"url"`
	Timeout      *time.Duration `json:"timeout,omitempty"`
	WaitSelector *string        `json:"wait_selector,omitempty"`
}

type OpenPageResponse struct {
	SessionID string  `json:"session_id"`
	Url       string  `json:"url"`
	Title     string  `json:"title"`
	Error     *string `json:"error,omitempty"`
}

func (tool *LongWebPageTool) openPageHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *OpenPageRequestOptions,
) (*mcp.CallToolResult, *OpenPageResponse, error) {
	spanCtx, localSpan := tool.tracer.Start(ctx, "mcp.tool.open_page")
	defer localSpan.End()

	if input.Url == nil || *input.Url == "" {
		return nil, nil, fmt.Errorf("url required")
	}
	openUrl := *input.Url
	if _, err := url.Parse(openUrl); err != nil {
		return nil, nil, fmt.Errorf("invalid url [%s]: %w", openUrl, err)
	}

	timeout := defaultTimeout
	if input.Timeout != nil {
		timeout = *input.Timeout
	}

	session, err := tool.sessions.Open(openUrl)
	if err != nil {
		return nil, nil, err
	}

	actions := []chromedp.Action{
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, err := page.AddScriptToEvaluateOnNewDocument(`
				Object.defineProperty(navigator, 'webdriver', {
					get: () => undefined,
				});
			`).Do(ctx)
			return err
		}),
		chromedp.Navigate(openUrl),
		chromedp.WaitReady("body", chromedp.ByQuery),
	}
	if input.WaitSelector != nil && *input.WaitSelector != "" {
		actions = append(actions, chromedp.WaitVisible(*input.WaitSelector, chromedp.ByQuery))
	}

	var title string
	actions = append(actions, chromedp.Title(&title))

	if err := session.Do(spanCtx, timeout, actions...); err != nil {
		// Navigation failed: don't leak the tab.
		_ = tool.sessions.Close(session.ID)
		return nil, nil, fmt.Errorf("open page [%s]: %w", openUrl, err)
	}

	return nil, &OpenPageResponse{
		SessionID: session.ID,
		Url:       openUrl,
		Title:     title,
	}, nil
}

// ---- scroll_page ----

type ScrollPageRequestOptions struct {
	SessionID *string        `json:"session_id"`
	Times     *int           `json:"times,omitempty"`
	DelayMs   *int           `json:"delay_ms,omitempty"`
	Timeout   *time.Duration `json:"timeout,omitempty"`
}

type ScrollPageResponse struct {
	ScrollHeight int64   `json:"scroll_height"`
	Error        *string `json:"error,omitempty"`
}

func (tool *LongWebPageTool) scrollPageHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *ScrollPageRequestOptions,
) (*mcp.CallToolResult, *ScrollPageResponse, error) {
	spanCtx, localSpan := tool.tracer.Start(ctx, "mcp.tool.scroll_page")
	defer localSpan.End()

	session, err := tool.requireSession(input.SessionID)
	if err != nil {
		return nil, nil, err
	}

	times := 3
	if input.Times != nil && *input.Times > 0 {
		times = *input.Times
	}
	delay := 800 * time.Millisecond
	if input.DelayMs != nil && *input.DelayMs > 0 {
		delay = time.Duration(*input.DelayMs) * time.Millisecond
	}
	timeout := defaultTimeout
	if input.Timeout != nil {
		timeout = *input.Timeout
	}

	var scrollHeight int64
	err = session.Do(spanCtx, timeout, chromedp.ActionFunc(func(ctx context.Context) error {
		for i := 0; i < times; i++ {
			if err := chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight)`, nil).Do(ctx); err != nil {
				return err
			}
			if err := chromedp.Sleep(delay).Do(ctx); err != nil {
				return err
			}
		}
		return chromedp.Evaluate(`document.body.scrollHeight`, &scrollHeight).Do(ctx)
	}))
	if err != nil {
		return nil, nil, fmt.Errorf("scroll page [%s]: %w", session.ID, err)
	}

	return nil, &ScrollPageResponse{ScrollHeight: scrollHeight}, nil
}

// ---- read_page ----

type ReadPageRequestOptions struct {
	SessionID *string        `json:"session_id"`
	Format    *string        `json:"format,omitempty"` // markdown (default) | text | html
	Timeout   *time.Duration `json:"timeout,omitempty"`
}

type ReadPageResponse struct {
	Text  *string `json:"text"`
	Error *string `json:"error,omitempty"`
}

func (tool *LongWebPageTool) readPageHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *ReadPageRequestOptions,
) (*mcp.CallToolResult, *ReadPageResponse, error) {
	spanCtx, localSpan := tool.tracer.Start(ctx, "mcp.tool.read_page")
	defer localSpan.End()

	session, err := tool.requireSession(input.SessionID)
	if err != nil {
		return nil, nil, err
	}

	format := "markdown"
	if input.Format != nil && *input.Format != "" {
		format = strings.ToLower(*input.Format)
	}
	timeout := defaultTimeout
	if input.Timeout != nil {
		timeout = *input.Timeout
	}

	pageURL, _ := url.Parse(session.URL)

	var text string
	err = session.Do(spanCtx, timeout, chromedp.ActionFunc(func(ctx context.Context) error {
		text, err = tool.extractContent(ctx, format, pageURL, session.URL)
		return err
	}))
	if err != nil {
		return nil, nil, fmt.Errorf("read page [%s]: %w", session.ID, err)
	}

	return nil, &ReadPageResponse{Text: new(text)}, nil
}

// ---- act_page ----

type ActPageRequestOptions struct {
	SessionID    *string        `json:"session_id"`
	Click        *string        `json:"click,omitempty"`         // CSS selector to click
	WaitSelector *string        `json:"wait_selector,omitempty"` // CSS selector to wait for
	SleepMs      *int           `json:"sleep_ms,omitempty"`      // pause after acting
	Eval         *string        `json:"eval,omitempty"`          // raw JS to evaluate
	Timeout      *time.Duration `json:"timeout,omitempty"`
}

type ActPageResponse struct {
	Result *string `json:"result,omitempty"`
	Error  *string `json:"error,omitempty"`
}

func (tool *LongWebPageTool) actPageHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *ActPageRequestOptions,
) (*mcp.CallToolResult, *ActPageResponse, error) {
	spanCtx, localSpan := tool.tracer.Start(ctx, "mcp.tool.act_page")
	defer localSpan.End()

	session, err := tool.requireSession(input.SessionID)
	if err != nil {
		return nil, nil, err
	}

	timeout := defaultTimeout
	if input.Timeout != nil {
		timeout = *input.Timeout
	}

	var actions []chromedp.Action
	if input.WaitSelector != nil && *input.WaitSelector != "" {
		actions = append(actions, chromedp.WaitVisible(*input.WaitSelector, chromedp.ByQuery))
	}
	if input.Click != nil && *input.Click != "" {
		actions = append(actions, chromedp.Click(*input.Click, chromedp.ByQuery))
	}
	var evalResult string
	if input.Eval != nil && *input.Eval != "" {
		actions = append(actions, chromedp.ActionFunc(func(ctx context.Context) error {
			res, _, err := runtime.Evaluate(*input.Eval).WithReturnByValue(true).WithAwaitPromise(true).Do(ctx)
			if err != nil {
				return err
			}
			if res != nil && len(res.Value) > 0 {
				evalResult = string(res.Value)
			}
			return nil
		}))
	}
	if input.SleepMs != nil && *input.SleepMs > 0 {
		actions = append(actions, chromedp.Sleep(time.Duration(*input.SleepMs)*time.Millisecond))
	}
	if len(actions) == 0 {
		return nil, nil, fmt.Errorf("act_page requires at least one of: click, wait_selector, eval, sleep_ms")
	}

	if err := session.Do(spanCtx, timeout, actions...); err != nil {
		return nil, nil, fmt.Errorf("act page [%s]: %w", session.ID, err)
	}

	resp := &ActPageResponse{}
	if evalResult != "" {
		resp.Result = new(evalResult)
	}
	return nil, resp, nil
}

// ---- close_page ----

type ClosePageRequestOptions struct {
	SessionID *string `json:"session_id"`
}

type ClosePageResponse struct {
	Closed bool    `json:"closed"`
	Error  *string `json:"error,omitempty"`
}

func (tool *LongWebPageTool) closePageHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *ClosePageRequestOptions,
) (*mcp.CallToolResult, *ClosePageResponse, error) {
	_, localSpan := tool.tracer.Start(ctx, "mcp.tool.close_page")
	defer localSpan.End()

	if input.SessionID == nil || *input.SessionID == "" {
		return nil, nil, fmt.Errorf("session_id required")
	}
	if err := tool.sessions.Close(*input.SessionID); err != nil {
		return nil, nil, err
	}
	return nil, &ClosePageResponse{Closed: true}, nil
}

// ---- list_pages ----

type ListPagesRequestOptions struct{}

type ListPagesResponse struct {
	Sessions []providers.SessionInfo `json:"sessions"`
}

func (tool *LongWebPageTool) listPagesHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *ListPagesRequestOptions,
) (*mcp.CallToolResult, *ListPagesResponse, error) {
	_, localSpan := tool.tracer.Start(ctx, "mcp.tool.list_pages")
	defer localSpan.End()
	return nil, &ListPagesResponse{Sessions: tool.sessions.List()}, nil
}

// ---- helpers ----

func (tool *LongWebPageTool) requireSession(id *string) (*providers.PageSession, error) {
	if id == nil || *id == "" {
		return nil, fmt.Errorf("session_id required")
	}
	return tool.sessions.Get(*id)
}

// extractContent reads the current DOM of the tab in the requested format.
// markdown runs the page through readability + turndown (same pipeline as
// get_web_page); text returns visible innerText; html returns raw outerHTML.
func (tool *LongWebPageTool) extractContent(ctx context.Context, format string, pageURL *url.URL, rawURL string) (string, error) {
	switch format {
	case "text":
		var out string
		if err := chromedp.Evaluate(`document.body?.innerText || ""`, &out).Do(ctx); err != nil {
			return "", err
		}
		return out, nil
	case "html":
		var out string
		if err := chromedp.Evaluate(`document.documentElement?.outerHTML || ""`, &out).Do(ctx); err != nil {
			return "", err
		}
		return out, nil
	default: // markdown
		res, _, err := runtime.Evaluate(snippetExtract).WithAwaitPromise(true).Do(ctx)
		if err != nil {
			tool.logger.Ctx(ctx).Sugar().Warnf("snippet evaluate failed, url: [%s]. error: %v", rawURL, err)
			return "", err
		}
		if strings.HasPrefix(res.Description, "SyntaxError") {
			return "", fmt.Errorf("extract failed: %s", res.Description)
		}
		if len(res.Value) == 0 {
			return "", fmt.Errorf("empty extract data from %s", rawURL)
		}
		var rawHTML string
		if err := json.Unmarshal(res.Value, &rawHTML); err != nil {
			return "", err
		}
		art, err := readability.FromReader(strings.NewReader(rawHTML), pageURL)
		if err != nil {
			return "", err
		}
		text, err := md.NewConverter("", true, nil).ConvertString(art.Content)
		if err != nil {
			return "", err
		}
		return text, nil
	}
}
