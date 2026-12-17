// Package launcher opens the web UI in an app window or the default browser.
package launcher

import (
	"fmt"
	"os/exec"
	"runtime"

	"radiogo/internal/config"
)

// Chromium-family browsers support --app=URL (a window without browser chrome).
var appBrowsers = []string{
	"chromium",
	"google-chrome-stable",
	"google-chrome",
	"brave",
	"brave-browser",
	"vivaldi",
	"microsoft-edge-stable",
}

// Open shows url according to mode (app | tab | none).
func Open(mode, url string) error {
	switch mode {
	case config.OpenNone:
		return nil
	case config.OpenApp:
		if openAppWindow(url) {
			return nil
		}
	}
	return openDefault(url)
}

func openAppWindow(url string) bool {
	for _, bin := range appBrowsers {
		path, err := exec.LookPath(bin)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, "--app="+url, "--class=radiogo", "--window-size=1280,820")
		if err := cmd.Start(); err != nil {
			continue
		}
		go cmd.Wait() // reap the child, ignore its exit status
		return true
	}
	return false
}

func openDefault(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open browser: %w (open %s manually)", err, url)
	}
	go cmd.Wait()
	return nil
}
