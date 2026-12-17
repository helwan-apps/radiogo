// Package config holds runtime settings parsed from flags and environment.
package config

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Version is overridden at build time:
//
//	go build -ldflags "-X radiogo/internal/config.Version=1.0.0"
var Version = "dev"

// Open modes for the launcher.
const (
	OpenApp  = "app"  // try a chromium-style "app window", fall back to default browser
	OpenTab  = "tab"  // default browser
	OpenNone = "none" // do not open anything
)

// Config is the full runtime configuration.
type Config struct {
	Host        string
	Port        int
	DataDir     string
	OpenMode    string
	ShowVersion bool

	UserAgent string
	CacheTTL  time.Duration
}

// Addr returns host:port suitable for net.Listen.
func (c *Config) Addr() string { return fmt.Sprintf("%s:%d", c.Host, c.Port) }

// URL returns the local URL of the web interface.
func (c *Config) URL() string { return fmt.Sprintf("http://%s:%d", c.Host, c.Port) }

// Load parses args (without the program name). Output of -h goes to out.
func Load(args []string, out io.Writer) (*Config, error) {
	cfg := &Config{
		UserAgent: "RadioGo/" + Version,
		CacheTTL:  30 * time.Minute,
	}

	defPort := 8787
	if v := os.Getenv("RADIOGO_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			defPort = p
		}
	}

	fs := flag.NewFlagSet("radiogo", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.StringVar(&cfg.Host, "host", "127.0.0.1", "address to listen on")
	fs.IntVar(&cfg.Port, "port", defPort, "port to listen on (env: RADIOGO_PORT)")
	fs.StringVar(&cfg.DataDir, "data-dir", defaultDataDir(), "directory for favorites and settings")
	fs.StringVar(&cfg.OpenMode, "open", OpenApp, "how to open the UI: app, tab or none")
	fs.BoolVar(&cfg.ShowVersion, "version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	switch cfg.OpenMode {
	case OpenApp, OpenTab, OpenNone:
	default:
		return nil, fmt.Errorf("invalid -open value %q (use app, tab or none)", cfg.OpenMode)
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("invalid -port value %d", cfg.Port)
	}
	return cfg, nil
}

func defaultDataDir() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "radiogo")
	}
	return filepath.Join(os.TempDir(), "radiogo")
}
