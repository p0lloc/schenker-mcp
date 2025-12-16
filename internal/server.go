package internal

import (
	"context"
	"fmt"

	"adoe.dev/schenker-mcp/internal/api"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	api api.SchenkerApi
}

func NewServer(api api.SchenkerApi) *Server {
	return &Server{
		api: api,
	}
}

func (s *Server) Run() {
	server := mcp.NewServer(&mcp.Implementation{Name: "schenker-mcp", Title: "Schenker MCP Server", Version: "v1.0.0"}, nil)

	openWorldHint := true
	mcp.AddTool(server, &mcp.Tool{Name: "get_shipment_details",
		Annotations: &mcp.ToolAnnotations{
			OpenWorldHint:  &openWorldHint,
			IdempotentHint: true,
			ReadOnlyHint:   true,
		},
		Description: "Returns shipment details for the given reference number"}, s.GetShipmentDetailsTool)

	fmt.Println("Running Schenker MCP server on STDIO")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		panic(err)
	}
}
