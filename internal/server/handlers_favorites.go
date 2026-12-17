package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"radiogo/internal/radio"
)

const maxFavoriteBody = 64 << 10

func (s *Server) handleFavoritesList(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.favs.List())
}

func (s *Server) handleFavoritesAdd(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFavoriteBody)

	var st radio.Station
	if err := json.NewDecoder(r.Body).Decode(&st); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !isStationID(st.ID) || strings.TrimSpace(st.Name) == "" || !isHTTPURL(st.URL) {
		writeError(w, http.StatusBadRequest, "station needs id, name and an http(s) url")
		return
	}
	if err := s.favs.Add(st); err != nil {
		s.log.Error("save favorite failed", "err", err)
		writeError(w, http.StatusInternalServerError, "could not save favorite")
		return
	}
	writeJSON(w, http.StatusOK, s.favs.List())
}

func (s *Server) handleFavoritesRemove(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isStationID(id) {
		writeError(w, http.StatusBadRequest, "invalid station id")
		return
	}
	if err := s.favs.Remove(id); err != nil {
		s.log.Error("remove favorite failed", "err", err)
		writeError(w, http.StatusInternalServerError, "could not remove favorite")
		return
	}
	writeJSON(w, http.StatusOK, s.favs.List())
}

func isHTTPURL(u string) bool {
	return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}
