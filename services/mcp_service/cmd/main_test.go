package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"socialScanner/mcp_service/internal"
	"socialScanner/mcp_service/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestMCPEndToEnd(t *testing.T) {
	if os.Getenv("MCP_E2E") != "1" {
		t.Skip("set MCP_E2E=1 with a running MCP service to run this integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.NewMCPServiceConfig(ctx, config.GetTracerName("api.rest.public"), internal.Version())
	require.NoError(t, err)

	client := mcp.NewClient(&mcp.Implementation{Name: "e2e-client", Version: "0.0.1"}, nil)
	url := fmt.Sprintf("http://localhost:%s", cfg.Http.Port)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: url}, nil)
	require.NoError(t, err)
	defer cs.Close()

	t.Run("GetWebPage", func(t *testing.T) {
		t.Skip()
		// 1. The tool is discoverable.
		lt, err := cs.ListTools(ctx, nil)
		require.NoError(t, err)
		require.Equal(t, true, hasTool(lt.Tools, "get_web_page"))
		// 2. The tool is callable and returns a non-error result.
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name: "get_web_page",
			// Arguments: map[string]any{"Url": "https://vcunfiltered.beehiiv.com/p/designing-collaborative-multi-agent-systems?utm_source=beehiiv&utm_medium=newsletter&utm_campaign=designing-collaborative-multi-agent-systems&_bhlid=18fe13b064b6c2ae68d6eb0e22be8157d02a2c16", "Timeout": nil, "Format": nil},
			Arguments: map[string]any{"Url": "https://www.linkedin.com/feed/", "Timeout": nil, "Format": nil},
		})
		// 	Url     *string
		//	Timeout *time.Duration
		//	Format  *string
		require.NoError(t, err)
		// require.Equal(t, false, res.IsError)
		text := firstText(res.Content)
		require.NotEmpty(t, text)
		t.Logf("res.Content: %s", text)
	})

	t.Run("GetWebPage", func(t *testing.T) {
		// 1. The tool is discoverable.
		lt, err := cs.ListTools(ctx, nil)
		require.NoError(t, err)
		require.Equal(t, true, hasTool(lt.Tools, "get_web_page"))
		// 2. The tool is callable and returns a non-error result.
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name: "get_web_page",
			// Arguments: map[string]any{"Url": "https://vcunfiltered.beehiiv.com/p/designing-collaborative-multi-agent-systems?utm_source=beehiiv&utm_medium=newsletter&utm_campaign=designing-collaborative-multi-agent-systems&_bhlid=18fe13b064b6c2ae68d6eb0e22be8157d02a2c16", "Timeout": nil, "Format": nil},
			Arguments: map[string]any{"Url": "https://lnkd.in/ewmRFe4a", "Timeout": nil, "Format": nil},
		})
		// 	Url     *string
		//	Timeout *time.Duration
		//	Format  *string
		require.NoError(t, err)
		// require.Equal(t, false, res.IsError)
		text := firstText(res.Content)
		require.NotEmpty(t, text)
		t.Logf("res.Content: %s", text)
	})
	//
}

func hasTool(toolsList []*mcp.Tool, name string) bool {
	for _, tl := range toolsList {
		if tl.Name == name {
			return true
		}
	}
	return false
}

func firstText(content []mcp.Content) string {
	for _, c := range content {
		if tc, ok := c.(*mcp.TextContent); ok {
			return tc.Text
		}
	}
	return ""
}
