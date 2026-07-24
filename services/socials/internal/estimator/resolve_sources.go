package estimator

import (
	"context"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/config"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// resolveSources normalises raw source lines into t.me channel links. Blank and
// comment lines are dropped, lnkd.in shortlinks are followed through the MCP
// get_web_page tool, and anything that is not a t.me link after resolution is
// skipped with a warning.
func resolveSources(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	sources []string,
	logger *common.Logger,
) ([]string, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: "e2e-client", Version: "0.0.1"}, nil)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: cfg.McpServerUrl}, nil)
	if err != nil {
		return nil, err
	}
	defer cs.Close()

	var links []string
	for _, raw := range sources {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		link := line
		if strings.HasPrefix(line, linkedInPrefix) {
			resolved, err := resolveLinkedIn(ctx, cs, line)
			if err != nil {
				logger.Ctx(ctx).Sugar().Warnf("resolve %s: %v", line, err)
				continue
			}
			link = resolved
		}

		if !strings.HasPrefix(link, "https://t.me/") {
			logger.Ctx(ctx).Sugar().Warnf("skip unsupported source: %s", link)
			continue
		}
		links = append(links, link)
	}

	return links, nil
}
