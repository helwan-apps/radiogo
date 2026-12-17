package server

import (
	"net/http"

	"radiogo/web"
)

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealth)

	mux.HandleFunc("GET /api/countries", s.handleCountries)
	mux.HandleFunc("GET /api/stations", s.handleStations)
	mux.HandleFunc("POST /api/click/{id}", s.handleClick)

	mux.HandleFunc("GET /api/favorites", s.handleFavoritesList)
	mux.HandleFunc("POST /api/favorites", s.handleFavoritesAdd)
	mux.HandleFunc("DELETE /api/favorites/{id}", s.handleFavoritesRemove)

	mux.Handle("GET /", http.FileServerFS(web.Static()))
	return mux
}
