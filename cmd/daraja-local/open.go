package main

import (
	"context"
	"net"
	"os/exec"
	"runtime"
	"time"

	"github.com/knnedy/daraja-local/internal/access"
)

// openBrowser opens link once the server at addr accepts connections.
func openBrowser(addr, link string) {
	for range 50 {
		if c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", link)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", link)
	default:
		cmd = exec.Command("xdg-open", link)
	}
	_ = cmd.Start()
}

// runningAt reports whether this account's Daraja Local already answers at addr: it must prove
// it holds the token kept in dataDir.
func runningAt(ctx context.Context, addr, dataDir string) bool {
	return access.Running(ctx, addr, access.ReadToken(dataDir))
}

// tokenLink is base with the access token, which the browser swaps for a cookie on first visit.
func tokenLink(base, token string) string {
	if token == "" {
		return base
	}
	return base + "?token=" + token
}
