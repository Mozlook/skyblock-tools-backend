package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"skyblock-daily/backend/internal/config"
	"skyblock-daily/backend/internal/httpx"
	"skyblock-daily/backend/internal/mayor"
)

type Dependencies struct {
	Config       config.Config
	MayorService *mayor.Service
}

func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/v1/mayor", handleMayor(deps.MayorService))

	return httpx.Chain(
		mux,
		httpx.Recover,
		httpx.SecurityHeaders,
		httpx.RequestLogger,
		httpx.CORS(deps.Config.CORSAllowedOrigin),
	)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"status":  "ok",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func handleMayor(service *mayor.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		response, err := service.Current(ctx)
		if err != nil {
			slog.Error("failed to get mayor data", "error", err)
			httpx.WriteError(w, http.StatusBadGateway, "upstream_error", "Failed to fetch mayor data")
			return
		}

		// No server-side cache by design. Frontend can still control refetch frequency.
		w.Header().Set("Cache-Control", "no-store")
		httpx.WriteJSON(w, http.StatusOK, response)
	}
}
