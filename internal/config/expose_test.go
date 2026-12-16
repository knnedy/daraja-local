package config

import (
	"bytes"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knnedy/daraja-local/internal/access"
)

func TestANetworkHostNeedsExpose(t *testing.T) {
	if _, err := Load(Flags{Host: "0.0.0.0", DataDir: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "-expose") {
		t.Fatalf("err %v, want a refusal naming -expose", err)
	}
}

func TestLocalModeIsHTTPWithAKeptToken(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(Flags{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TLS != nil || !strings.HasPrefix(cfg.URL("/"), "http://127.0.0.1:") {
		t.Errorf("local mode serves %s", cfg.URL("/"))
	}
	if cfg.Token == "" || cfg.Token != access.ReadToken(dir) {
		t.Errorf("token %q isn't the kept one", cfg.Token)
	}
	again, _ := Load(Flags{DataDir: dir})
	if again.Token != cfg.Token {
		t.Error("the local token changed between runs")
	}
}

func TestExposeServesHTTPSWithAKeptCertificateAndAFreshToken(t *testing.T) {
	dir := t.TempDir()
	a, err := Load(Flags{Host: "0.0.0.0", Expose: true, DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load(Flags{Host: "0.0.0.0", Expose: true, DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if a.TLS == nil || !strings.HasPrefix(a.URL("/"), "https://0.0.0.0:") || a.Fingerprint == "" {
		t.Fatalf("exposed: %s, fingerprint %q", a.URL("/"), a.Fingerprint)
	}
	if a.Fingerprint != b.Fingerprint {
		t.Error("the certificate wasn't kept between runs")
	}
	if a.Token == b.Token || a.Token == access.ReadToken(dir) {
		t.Error("an exposed run must get a new token, not the kept local one")
	}
	if info, err := os.Stat(filepath.Join(dir, "tls", "key.pem")); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("key file: %v %v", info, err)
	}
}

func TestTLSFlags(t *testing.T) {
	dir := t.TempDir()
	certPEM, keyPEM, err := selfSigned()
	if err != nil {
		t.Fatal(err)
	}
	certFile, keyFile := filepath.Join(dir, "c.pem"), filepath.Join(dir, "k.pem")
	os.WriteFile(certFile, certPEM, 0o600)
	os.WriteFile(keyFile, keyPEM, 0o600)

	cfg, err := Load(Flags{DataDir: dir, TLSCert: certFile, TLSKey: keyFile})
	if err != nil || cfg.TLS == nil || !bytes.Equal(cfg.TLS.Certificates[0].Certificate[0], mustDER(t, certPEM)) {
		t.Fatalf("given certificate not served: %v", err)
	}
	if _, err := Load(Flags{DataDir: dir, TLSCert: certFile}); err == nil || !strings.Contains(err.Error(), "go together") {
		t.Errorf("cert without key: %v", err)
	}
}

func mustDER(t *testing.T, certPEM []byte) []byte {
	t.Helper()
	block, _ := pem.Decode(certPEM)
	if block == nil {
		t.Fatal("no PEM block")
	}
	return block.Bytes
}
