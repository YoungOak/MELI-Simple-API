package service

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// Start initializes and starts the REST API server
func Start() error {
	// Setup new router with the standard mux server & the huma framework
	router := http.NewServeMux()
	api := humago.New(router, huma.DefaultConfig("MELI API", "0.0.0"))
	setupAPI(api)

	addr := "127.0.0.1:8080"
	slog.Info("Server started", "address", addr)
	return http.ListenAndServe(addr, router)
}

func setupAPI(api huma.API) huma.API {
	// Add middlewares
	api.UseMiddleware(middlewareCallLogger)

	// Health Endpoint
	huma.Register(api, operationHealth, handlerHealth)

	// List Endpoint
	huma.Register(api, operationList, handlerList)

	// Compare Endpoint
	huma.Register(api, operationCompare, handlerCompare)

	return api
}

func middlewareCallLogger(ctx huma.Context, next func(huma.Context)) {
	reqID := fmt.Sprintf("%d", rand.IntN(9000)+1000)
	ctx.SetHeader("request-id", reqID)
	slog.InfoContext(ctx.Context(), "Received request", "path", ctx.Operation().Path, "method", ctx.Operation().Method)
	next(ctx)
	slog.InfoContext(ctx.Context(), "Responded to request", "path", ctx.Operation().Path, "status", int(ctx.Status()))
}

// ------------------------------------------------------------------ //
//
//	Health Request
//
// ------------------------------------------------------------------ //
var operationHealth = huma.Operation{
	Method:        http.MethodGet,
	Path:          "/health",
	Description:   "Health endpoint to verify service is up and running.",
	DefaultStatus: http.StatusOK,
}

func handlerHealth(ctx context.Context, i *struct{}) (*struct{}, error) {
	return nil, nil
}

// ------------------------------------------------------------------ //
//
//	List Request
//
// ------------------------------------------------------------------ //
type listResponse struct {
	Body []string
}

var operationList = huma.Operation{
	Method:        http.MethodGet,
	Path:          "/list",
	Description:   "Lists all available products to compare.",
	DefaultStatus: http.StatusOK,
}

func handlerList(ctx context.Context, i *struct{}) (*listResponse, error) {
	itemNames, err := ListItems(ctx)
	return &listResponse{
		Body: itemNames,
	}, err
}

// ------------------------------------------------------------------ //
//
//	Compare Request
//
// ------------------------------------------------------------------ //
type compareRequest struct {
	Body struct {
		Items []string `json:"items" minItems:"2"`
	}
}
type compareResponse struct {
	Body struct {
		Summary ComparisonSummary `json:"summary"`
		Items   []Item            `json:"items"`
	}
}

var operationCompare = huma.Operation{
	Method:        http.MethodGet,
	Path:          "/compare",
	Description:   "Returns all details of the queried products.",
	DefaultStatus: http.StatusOK,
	RequestBody: &huma.RequestBody{
		Content: map[string]*huma.MediaType{},
	},
}

func handlerCompare(ctx context.Context, i *compareRequest) (*compareResponse, error) {
	summary, items, err := CompareItems(ctx, i.Body.Items)
	if err != nil {
		slog.ErrorContext(ctx, "compareison failed", "error", err.Error())
	}
	resp := &compareResponse{}
	if len(items) == 0 {
		return resp, huma.Error404NotFound(fmt.Sprintf("no valid item names to compare: %v", i.Body.Items))
	}
	resp.Body.Items = items
	resp.Body.Summary = *summary
	return resp, err
}
