package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/fx"
)

type RegisterParams struct {
	fx.In
	Server *mcp.Server
	Tools  []Tool `group:"tools"`
}

var Module = fx.Module("tools",
	fx.Provide(
		fx.Annotate(NewGetWebPageTool, fx.As(new(Tool)), fx.ResultTags(`group:"tools"`)),
		fx.Annotate(NewLongWebPageTool, fx.As(new(Tool)), fx.ResultTags(`group:"tools"`)),
	),
	fx.Invoke(Register),
)

type Tool interface {
	Register(server *mcp.Server)
}

func Register(p RegisterParams) {
	for _, tool := range p.Tools {
		tool.Register(p.Server)
	}
}
