package providers

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"socialScanner/mcp_service/internal"
	"socialScanner/mcp_service/internal/config"
)

func NewMcpServer(cfg *config.MCPServiceConfig) *mcp.Server {
	return mcp.NewServer(
		&mcp.Implementation{
			Name:    internal.AppName,
			Version: internal.Version(),
		},
		&mcp.ServerOptions{
			Instructions: "iqdispatch is platform for assistance dispatcher make maximum profit. " +
				"For comprehensive documentation optimized for LLMs, see https://socialScanner/llms.txt",
		},
	)
}
