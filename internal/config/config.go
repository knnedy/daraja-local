package config

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/knnedy/daraja-local/internal/access"
	"github.com/knnedy/daraja-local/internal/network"
)

// DefaultPort is daraja-local's preferred port.
const DefaultPort = 7060

// Config holds everything main.go needs to boot the server
type Config struct {
	Host    string
	Port    int
	DataDir string
	DBPath  string
	IsDev   bool
	Expose  bool
	Token   string // required for the dashboard; none only in development
	// TLS serves HTTPS; always set when exposed. Fingerprint identifies its certificate.
	TLS         *tls.Config
	Fingerprint string
}

// Flags are command-line overrides; an empty field falls back to the environment, then the default.
type Flags struct {
	Port    string
	DataDir string
	Host    string
	Expose  bool // explicit opt-in to bind a non-loopback interface
	// TLSCert and TLSKey serve HTTPS with the user's certificate instead of a made one.
	TLSCert, TLSKey string
}

func Load(f Flags) (*Config, error) {
	host := "127.0.0.1"
	if f.Host != "" {
		host = f.Host
	}
	if !access.IsLoopback(host) && !f.Expose {
		return nil, fmt.Errorf("refusing to bind %s: other machines could reach it; pass -expose to allow it (the dashboard then needs a new access token each run, over HTTPS)", host)
	}
	dataDir, err := ResolveDataDir(f.DataDir)
	if err != nil {
		return nil, fmt.Errorf("config: resolve data dir: %w", err)
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("config: create data dir %s: %w", dataDir, err)
	}

	port, err := resolvePort(f.Port)
	if err != nil {
		return nil, fmt.Errorf("config: resolve port: %w", err)
	}

	cfg := &Config{
		Host:    host,
		Port:    port,
		DataDir: dataDir,
		DBPath:  filepath.Join(dataDir, "daraja.db"),
		IsDev:   os.Getenv("DARAJA_LOCAL_ENV") == "development",
		Expose:  f.Expose,
	}
	switch {
	case f.Expose: // new each run: a link shared once must not open it for good
		cfg.Token, err = access.NewToken()
	case cfg.IsDev: // Next's dev server on :3000 calls the API
	default:
		cfg.Token, err = access.KeptToken(dataDir)
	}
	if err != nil {
		return nil, fmt.Errorf("config: access token: %w", err)
	}
	f.DataDir = dataDir
	if cfg.TLS, err = loadTLS(f); err != nil {
		return nil, fmt.Errorf("config: https: %w", err)
	}
	cfg.Fingerprint = fingerprint(cfg.TLS)
	return cfg, nil
}

// Addr is the listen address.
func (c *Config) Addr() string { return net.JoinHostPort(c.Host, strconv.Itoa(c.Port)) }

// URL is path on this server, https when TLS is on.
func (c *Config) URL(path string) string {
	scheme := "http"
	if c.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Addr() + path
}

// ResolveDataDir picks -data-dir, then DARAJA_LOCAL_DATA_DIR, then ~/.daraja-local.
func ResolveDataDir(flag string) (string, error) {
	if flag != "" {
		return flag, nil
	}
	if dir := os.Getenv("DARAJA_LOCAL_DATA_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".daraja-local"), nil
}

// PinnedPort is -port, else DARAJA_LOCAL_PORT, with the name to report it by; "" when neither is set.
func PinnedPort(flag string) (raw, name string) {
	if flag != "" {
		return flag, "-port"
	}
	return os.Getenv("DARAJA_LOCAL_PORT"), "DARAJA_LOCAL_PORT"
}

// A pinned port must be free: Load fails rather than move to another one. Unpinned, the first free from 7060 is used.
func resolvePort(flag string) (int, error) {
	if raw, name := PinnedPort(flag); raw != "" {
		pinned, err := strconv.Atoi(raw)
		if err != nil || pinned < 1 || pinned > 65535 {
			return 0, fmt.Errorf("%s %q is not a valid port (use 1-65535)", name, raw)
		}
		if !portFree(pinned) {
			return 0, fmt.Errorf("%s %d is already in use", name, pinned)
		}
		return pinned, nil
	}
	return network.FindAvailablePort(DefaultPort)
}

func portFree(port int) bool {
	found, err := network.FindAvailablePort(port)
	return err == nil && found == port
}
