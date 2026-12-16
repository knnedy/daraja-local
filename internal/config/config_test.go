package config

import (
	"net"
	"strconv"
	"strings"
	"testing"
)

func TestFlagsOverrideTheEnvironment(t *testing.T) {
	t.Setenv("DARAJA_LOCAL_DATA_DIR", t.TempDir())
	t.Setenv("DARAJA_LOCAL_PORT", "not-a-port")
	dir := t.TempDir()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()

	cfg, err := Load(Flags{Port: strconv.Itoa(port), DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != port || cfg.DataDir != dir {
		t.Errorf("got port %d dir %s, want %d %s", cfg.Port, cfg.DataDir, port, dir)
	}
}

func TestAPinnedPortInUseNamesItsSource(t *testing.T) {
	t.Setenv("DARAJA_LOCAL_DATA_DIR", t.TempDir())
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	busy := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)

	if _, err := Load(Flags{Port: busy}); err == nil || !strings.Contains(err.Error(), "-port "+busy+" is already in use") {
		t.Errorf("err %v", err)
	}
	t.Setenv("DARAJA_LOCAL_PORT", busy)
	if _, err := Load(Flags{}); err == nil || !strings.Contains(err.Error(), "DARAJA_LOCAL_PORT") {
		t.Errorf("err %v", err)
	}
}
