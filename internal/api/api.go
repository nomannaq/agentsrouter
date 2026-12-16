// Package api is the HTTP shell: thin handlers that call domain services.
package api

import (
	"context"

	"app/internal/api/gen"
)

// Server implements gen.StrictServerInterface. Its fields are the domain
// services it calls; it holds no logic of its own.
type Server struct{}

var _ gen.StrictServerInterface = (*Server)(nil)

func (s *Server) GetHealth(_ context.Context, _ gen.GetHealthRequestObject) (gen.GetHealthResponseObject, error) {
	return gen.GetHealth200JSONResponse{Status: gen.HealthStatusOk}, nil
}
