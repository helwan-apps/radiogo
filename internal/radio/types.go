// Package radio talks to the community radio-browser.info directory.
package radio

import (
	"net/url"
	"strconv"
	"strings"
)

// Country is a country that has at least one working station.
type Country struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	StationCount int    `json:"stationCount"`
}

// Station is the trimmed-down station model used by the UI and favorites.
type Station struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Homepage    string `json:"homepage,omitempty"`
	Favicon     string `json:"favicon,omitempty"`
	Tags        string `json:"tags,omitempty"`
	Country     string `json:"country,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	Language    string `json:"language,omitempty"`
	Codec       string `json:"codec,omitempty"`
	Bitrate     int    `json:"bitrate,omitempty"`
	Votes       int    `json:"votes,omitempty"`
	HLS         bool   `json:"hls,omitempty"`
}

// SearchParams describes a station query.
type SearchParams struct {
	CountryCode string
	Name        string
	Tag         string
	Order       string // votes | clickcount | clicktrend | name | bitrate
	Reverse     bool
	Limit       int
	Offset      int
}

// Values converts the params into radio-browser query parameters.
func (p SearchParams) Values() url.Values {
	v := url.Values{}
	v.Set("hidebroken", "true")
	v.Set("order", p.Order)
	v.Set("reverse", strconv.FormatBool(p.Reverse))
	v.Set("limit", strconv.Itoa(p.Limit))
	v.Set("offset", strconv.Itoa(p.Offset))
	if p.CountryCode != "" {
		v.Set("countrycode", p.CountryCode)
	}
	if p.Name != "" {
		v.Set("name", p.Name)
	}
	if p.Tag != "" {
		v.Set("tag", p.Tag)
	}
	return v
}

// CacheKey is a stable key for caching a query.
func (p SearchParams) CacheKey() string {
	return strings.Join([]string{
		p.CountryCode, strings.ToLower(p.Name), strings.ToLower(p.Tag), p.Order,
		strconv.FormatBool(p.Reverse), strconv.Itoa(p.Limit), strconv.Itoa(p.Offset),
	}, "|")
}

// --- raw API payloads -------------------------------------------------

type rawCountry struct {
	Name         string `json:"name"`
	Code         string `json:"iso_3166_1"`
	StationCount int    `json:"stationcount"`
}

type rawStation struct {
	UUID        string `json:"stationuuid"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	URLResolved string `json:"url_resolved"`
	Homepage    string `json:"homepage"`
	Favicon     string `json:"favicon"`
	Tags        string `json:"tags"`
	Country     string `json:"country"`
	CountryCode string `json:"countrycode"`
	Language    string `json:"language"`
	Codec       string `json:"codec"`
	Bitrate     int    `json:"bitrate"`
	Votes       int    `json:"votes"`
	HLS         int    `json:"hls"`
}

func (r rawStation) toStation() Station {
	stream := r.URLResolved
	if stream == "" {
		stream = r.URL
	}
	return Station{
		ID:          r.UUID,
		Name:        strings.TrimSpace(r.Name),
		URL:         stream,
		Homepage:    r.Homepage,
		Favicon:     r.Favicon,
		Tags:        r.Tags,
		Country:     r.Country,
		CountryCode: r.CountryCode,
		Language:    r.Language,
		Codec:       r.Codec,
		Bitrate:     r.Bitrate,
		Votes:       r.Votes,
		HLS:         r.HLS == 1,
	}
}
