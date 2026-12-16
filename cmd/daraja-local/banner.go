package main

import (
	"github.com/knnedy/daraja-local/internal/config"
	"net"
	"strconv"
	"strings"

	"fmt"

	"charm.land/lipgloss/v2"
)

// Version is set at build time via -ldflags "-X main.Version=...".
// Defaults to "dev" for local builds.
var Version = "dev"

// wordmark is DARAJA in block letters. "-local" is appended as its own
// styled line in printBanner, not baked in here, so it can carry a
// different color than the block art.
const wordmark = `
██████╗  █████╗ ██████╗  █████╗      ██╗ █████╗ 
██╔══██╗██╔══██╗██╔══██╗██╔══██╗     ██║██╔══██╗
██║  ██║███████║██████╔╝███████║     ██║███████║
██║  ██║██╔══██║██╔══██╗██╔══██║██   ██║██╔══██║
██████╔╝██║  ██║██║  ██║██║  ██║╚█████╔╝██║  ██║
╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝ ╚════╝ ╚═╝  ╚═╝`

// wordmarkWidth is the fixed column width of each line in wordmark (48
// chars), used to right-align "-local" under the block art.
const wordmarkWidth = 48

// printBanner shows where to reach Daraja Local; an exposed copy's link carries its one-run token.
func printBanner(cfg *config.Config, link string) {
	// M-Pesa brand palette, matching the frontend's established design
	// system: green + amber + blue.
	mpesaGreen := lipgloss.Color("#00A651")
	mpesaGreenDim := lipgloss.Color("#00875A")
	amber := lipgloss.Color("#F5A623")
	blue := lipgloss.Color("#2F80ED")
	textPrimary := lipgloss.Color("#F0EFEA")
	textSecondary := lipgloss.Color("#8A8A86")
	textTertiary := lipgloss.Color("#606060")

	logo := lipgloss.NewStyle().Foreground(mpesaGreen).Render(wordmark)

	// "-local" is the app's actual name suffix (daraja-local), rendered
	// on its own line in blue so it reads as distinct from the DARAJA
	// block, right-aligned to sit directly under the block's right edge.
	suffix := lipgloss.NewStyle().Bold(true).Foreground(blue).
		Render(fmt.Sprintf("%*s", wordmarkWidth, "-local"))

	version := lipgloss.NewStyle().Foreground(textTertiary).Render("v" + Version)

	tagline := lipgloss.NewStyle().Foreground(textSecondary).
		Render("local M-Pesa Daraja API emulator")

	shown := browserLink(cfg, cfg.URL("/"))
	if cfg.Expose {
		shown = strings.Replace(link, cfg.Addr(), net.JoinHostPort(lanHost(cfg.Host), strconv.Itoa(cfg.Port)), 1)
	}
	url := lipgloss.NewStyle().Bold(true).Foreground(textPrimary).Render(shown)

	dbStyled := lipgloss.NewStyle().Foreground(amber).Render(cfg.DBPath)

	label := lipgloss.NewStyle().Foreground(mpesaGreenDim)

	fmt.Println(logo)
	fmt.Println(suffix)
	fmt.Println()
	fmt.Printf("  %s   %s\n", version, tagline)
	fmt.Printf("  %s  %s\n", label.Render("running at"), url)
	fmt.Printf("  %s        %s\n", label.Render("database"), dbStyled)
	if cfg.Expose {
		note := lipgloss.NewStyle().Foreground(textSecondary)
		fmt.Printf("  %s     %s\n", label.Render("certificate"), note.Render(cfg.Fingerprint))
		fmt.Printf("  %s       %s\n", label.Render("apps use"), lipgloss.NewStyle().Bold(true).Foreground(textPrimary).Render("http://"+net.JoinHostPort(lanHost(cfg.Host), strconv.Itoa(cfg.Port))))
		fmt.Println()
		fmt.Println(note.Render("  Other machines can reach this address. The dashboard needs the link above, over HTTPS; it"))
		fmt.Println(note.Render("  changes each run. Apps call Daraja's API over HTTP or HTTPS with their consumer key and secret."))
	}
	fmt.Println()
}

// lanHost is the address other machines use for host: for a wildcard, this machine's first LAN IPv4.
func lanHost(host string) string {
	if ip := net.ParseIP(host); ip == nil || !ip.IsUnspecified() {
		return host
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsGlobalUnicast() {
			return n.IP.String()
		}
	}
	return host
}
