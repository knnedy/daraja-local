package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/knnedy/daraja-local/internal/network"
)

// DefaultPort is daraja-local's preferred port.
const DefaultPort = 7060

// Config holds everything main.go needs to boot the server
type Config struct {
	Port    int
	DataDir string
	DBPath  string
	IsDev   bool
}

// Flags are command-line overrides; an empty field falls back to the environment, then the default.
type Flags struct {
	Port    string
	DataDir string
}

func Load(f Flags) (*Config, error) {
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

	isDev := os.Getenv("DARAJA_LOCAL_ENV") == "development"

	return &Config{
		Port:    port,
		DataDir: dataDir,
		DBPath:  filepath.Join(dataDir, "daraja.db"),
		IsDev:   isDev,
	}, nil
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
