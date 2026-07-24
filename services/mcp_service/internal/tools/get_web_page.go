package tools

import (
	"context"
	_ "embed"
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

//go:embed turndown_snippet.js
var SnippetExtract string

type GetWebPageTool struct {
	chrome *providers.RemoteChrome
	tracer trace.Tracer
	logger *common.Logger
}

func NewGetWebPageTool(
	chrome *providers.RemoteChrome,
	tracer trace.Tracer,
	logger *common.Logger,
) *GetWebPageTool {
	return &GetWebPageTool{
		chrome: chrome,
		tracer: tracer,
		logger: logger,
	}
}

func (tool *GetWebPageTool) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "get_web_page",
		Annotations: &mcp.ToolAnnotations{
			Title:          "Get web page",
			ReadOnlyHint:   true,
			IdempotentHint: true,
			OpenWorldHint:  new(true),
		},
		Description: Operations["get_web_page"].Description,
	}, tool.getWebPageHandler)
}

const defaultTimeout = 60 * time.Second

func (tool *GetWebPageTool) getWebPageHandler(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input *WebPageRequestOptions,
) (*mcp.CallToolResult, *WebPageResponse, error) {
	spanCtx, localSpan := tool.tracer.Start(ctx, "mcp.tool.get_web_page")
	defer localSpan.End()

	if input.Url == nil || *input.Url == "" {
		return nil, nil, fmt.Errorf("url required")
	}
	extractUrl := *input.Url

	parsedUrl, err := url.Parse(extractUrl)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid url [%s]: %w", extractUrl, err)
	}

	timeout := defaultTimeout
	if input.Timeout != nil {
		timeout = *input.Timeout
	}
	tabCtx, tabCancel := chromedp.NewContext(tool.chrome.Ctx)
	defer tabCancel()

	tabCtx, timeoutCancel := context.WithTimeout(tabCtx, timeout)
	defer timeoutCancel()
	stop := context.AfterFunc(spanCtx, tabCancel)
	defer stop()

	runCtx := mergeValues(tabCtx, spanCtx)

	var extractText, rawHTML string
	err = chromedp.Run(runCtx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, err := page.AddScriptToEvaluateOnNewDocument(`
				Object.defineProperty(navigator, 'webdriver', {
					get: () => undefined,
				});
			`).Do(ctx)
			return err
		}),
		chromedp.Navigate(extractUrl),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.ActionFunc(func(ctx context.Context) error {
			res, _, err := runtime.Evaluate(snippetExtract).WithAwaitPromise(true).Do(ctx)
			if err != nil {
				tool.logger.Ctx(ctx).Sugar().Warnf("snippet evaluate failed, url: [%s]. error: %v", extractUrl, err)
				return err
			}
			if strings.HasPrefix(res.Description, "SyntaxError") {
				tool.logger.Ctx(ctx).Sugar().Warnf("extract evaluate failed url: [%s]. error: %s", extractUrl, res.Description)
				return fmt.Errorf("extract failed: %s", res.Description)
			}
			if len(res.Value) == 0 {
				tool.logger.Ctx(ctx).Sugar().Warnf("empty extract data from %s", extractUrl)
				return fmt.Errorf("empty extract data from %s", extractUrl)
			}

			if err := json.Unmarshal(res.Value, &rawHTML); err != nil {
				tool.logger.Ctx(ctx).Sugar().Warnf("failed get raw html: %s; %v", extractUrl, err)
				return err
			}
			art, err := readability.FromReader(strings.NewReader(rawHTML), parsedUrl)
			if err != nil {
				tool.logger.Ctx(ctx).Sugar().Warnf("readability failed: %s; %v", extractUrl, err)
				return err
			}

			extractText, err = md.NewConverter("", true, nil).ConvertString(art.Content)
			if err != nil {
				tool.logger.Ctx(ctx).Sugar().Warnf("failed converter html to md: %s; %v", extractUrl, err)
				return err
			}

			return nil
		}),
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, &WebPageResponse{
		Text: new(extractText),
	}, nil
}

type WebPageRequestOptions struct {
	Url     *string
	Timeout *time.Duration
	Format  *string
}

type WebPageResponse struct {
	Text  *string `json:"text"`
	Error *string `json:"error,omitempty"`
}

type valueFallbackCtx struct {
	context.Context                 // lifetime: Deadline/Done/Err (tabCtx)
	values          context.Context // fallback for Value lookups (spanCtx)
}

func (c valueFallbackCtx) Value(key any) any {
	if v := c.Context.Value(key); v != nil {
		return v
	}
	return c.values.Value(key)
}

func mergeValues(base, values context.Context) context.Context {
	return valueFallbackCtx{Context: base, values: values}
}

var snippetExtract = `
(() => {
	// return document.body?.innerText?.trim() || "";
	return document.documentElement?.outerHTML || "";
})()`

var snippetExtractByTree = `
(() = > {
const walker = document.createTreeWalker(
document.body,
NodeFilter.SHOW_TEXT,
{
acceptNode(node) {
const tag = node.parentElement?.tagName;
if (tag == = "SCRIPT" || tag == = "STYLE" || tag == = "NOSCRIPT")
return NodeFilter.FILTER_REJECT;
return node.textContent.trim()
? NodeFilter.FILTER_ACCEPT: NodeFilter.FILTER_REJECT;
}
}
);
const parts = [];
let node;
while ((node = walker.nextNode())) parts.push(node.textContent.trim());
return parts.join("\n");
})()`
