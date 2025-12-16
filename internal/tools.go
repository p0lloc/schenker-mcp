package internal

import (
	"context"

	"adoe.dev/schenker-mcp/internal/api"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Input struct {
	ShipmentId string `json:"shipmentId" jsonschema:"reference number of the shipment"`
}

func (s *Server) GetShipmentDetailsTool(ctx context.Context, req *mcp.CallToolRequest, input Input) (
	*mcp.CallToolResult,
	api.DetailsResponse,
	error,
) {
	details, err := s.api.GetPackageDetails(input.ShipmentId)
	if err != nil {
		return nil, api.DetailsResponse{}, err
	}

	return nil, details, nil
}
