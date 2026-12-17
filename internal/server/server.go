// Package server wires the HTTP API and the embedded web UI together.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"radiogo/internal/cache"
	"radiogo/internal/config"
	"radiogo/internal/favorites"
	"radiogo/internal/radio"
)

// Server holds the dependencies shared by all handlers.
type Server struct {
	cfg  *config.Config
	log  *slog.Logger
	api  *radio.Client
	favs *favorites.Store

	countries *cache.TTL[[]radio.Country]
	stations  *cache.TTL[[]radio.Station]
}

// New builds a Server.
func New(cfg *config.Config, log *slog.Logger, api *radio.Client, favs *favorites.Store) *Server {
	return &Server{
		cfg:       cfg,
		log:       log,
		api:       api,
		favs:      favs,
		countries: cache.New[[]radio.Country](6*time.Hour, 4),
		stations:  cache.New[[]radio.Station](cfg.CacheTTL, 500),
	}
}

// Handler returns the fully wrapped http.Handler.
func (s *Server) Handler() http.Handler {
	return chain(s.routes(), s.recoverer, s.logger, securityHeaders)
}
