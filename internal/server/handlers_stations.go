package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"radiogo/internal/radio"
)

var allowedOrders = map[string]bool{
	"votes": true, "clickcount": true, "clicktrend": true, "name": true, "bitrate": true,
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("radiogo"))
}

func (s *Server) handleCountries(w http.ResponseWriter, r *http.Request) {
	if list, ok := s.countries.Get("all"); ok {
		writeJSON(w, http.StatusOK, list)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	list, err := s.api.Countries(ctx)
	if err != nil {
		s.log.Warn("countries lookup failed", "err", err)
		writeError(w, http.StatusBadGateway, "could not reach the radio directory")
		return
	}
	s.countries.Set("all", list)
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleStations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	p := radio.SearchParams{
		CountryCode: strings.ToUpper(strings.TrimSpace(q.Get("country"))),
		Name:        strings.TrimSpace(q.Get("q")),
		Tag:         strings.TrimSpace(q.Get("tag")),
		Order:       q.Get("order"),
		Limit:       intParam(r, "limit", 60, 1, 200),
		Offset:      intParam(r, "offset", 0, 0, 100000),
	}
	if p.CountryCode != "" && !isCountryCode(p.CountryCode) {
		writeError(w, http.StatusBadRequest, "invalid country code")
		return
	}
	if !allowedOrders[p.Order] {
		p.Order = "votes"
	}
	p.Reverse = p.Order != "name"

	key := p.CacheKey()
	if list, ok := s.stations.Get(key); ok {
		writeJSON(w, http.StatusOK, list)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	list, err := s.api.Stations(ctx, p)
	if err != nil {
		s.log.Warn("station search failed", "err", err)
		writeError(w, http.StatusBadGateway, "could not reach the radio directory")
		return
	}
	s.stations.Set(key, list)
	writeJSON(w, http.StatusOK, list)
}

// handleClick reports a play to the directory. It is best effort: the player
// never waits for it, and failures are only logged.
func (s *Server) handleClick(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isStationID(id) {
		writeError(w, http.StatusBadRequest, "invalid station id")
		return
	}
	w.WriteHeader(http.StatusNoContent)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.api.Click(ctx, id); err != nil {
			s.log.Debug("click report failed", "err", err)
		}
	}()
}

func isCountryCode(s string) bool {
	if len(s) != 2 {
		return false
	}
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

// Station ids are UUIDs: 36 chars of hex digits and dashes.
func isStationID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F', c == '-':
		default:
			return false
		}
	}
	return true
}
