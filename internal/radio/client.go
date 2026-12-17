package radio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"
)

const mirrorTTL = time.Hour

// Client is a small radio-browser.info API client with mirror fail-over.
type Client struct {
	http      *http.Client
	userAgent string

	mu        sync.Mutex
	mirrors   []string
	mirrorsAt time.Time
}

// NewClient creates a client. The API asks every app to send a User-Agent.
func NewClient(userAgent string) *Client {
	return &Client{
		http:      &http.Client{Timeout: 15 * time.Second},
		userAgent: userAgent,
	}
}

func (c *Client) currentMirrors(ctx context.Context) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.mirrors) == 0 || time.Since(c.mirrorsAt) > mirrorTTL {
		c.mirrors = discoverMirrors(ctx)
		c.mirrorsAt = time.Now()
	}
	return append([]string(nil), c.mirrors...)
}

// get tries each mirror until one answers with HTTP 200.
func (c *Client) get(ctx context.Context, method, path string, q url.Values, out any) error {
	var lastErr error
	for _, host := range c.currentMirrors(ctx) {
		u := url.URL{Scheme: "https", Host: host, Path: path, RawQuery: q.Encode()}
		req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", c.userAgent)
		req.Header.Set("Accept", "application/json")

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		err = decode(resp, out)
		if err == nil {
			return nil
		}
		lastErr = fmt.Errorf("%s: %w", host, err)
	}
	if lastErr == nil {
		lastErr = errors.New("no radio-browser mirrors available")
	}
	return lastErr
}

func decode(resp *http.Response, out any) error {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	if out == nil {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(out)
}

// Countries returns every country that has working stations, sorted by name.
func (c *Client) Countries(ctx context.Context) ([]Country, error) {
	var raw []rawCountry
	q := url.Values{"hidebroken": {"true"}, "order": {"name"}}
	if err := c.get(ctx, http.MethodGet, "/json/countries", q, &raw); err != nil {
		return nil, err
	}
	out := make([]Country, 0, len(raw))
	for _, r := range raw {
		if len(r.Code) != 2 || r.StationCount == 0 {
			continue
		}
		out = append(out, Country{Name: r.Name, Code: r.Code, StationCount: r.StationCount})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Stations runs a station search.
func (c *Client) Stations(ctx context.Context, p SearchParams) ([]Station, error) {
	var raw []rawStation
	if err := c.get(ctx, http.MethodGet, "/json/stations/search", p.Values(), &raw); err != nil {
		return nil, err
	}
	out := make([]Station, 0, len(raw))
	for _, r := range raw {
		s := r.toStation()
		if s.ID == "" || s.URL == "" || s.Name == "" {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

// Click tells the directory that a station was played (used for popularity).
func (c *Client) Click(ctx context.Context, stationID string) error {
	return c.get(ctx, http.MethodGet, "/json/url/"+url.PathEscape(stationID), nil, nil)
}
