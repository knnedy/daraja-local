// Package access decides who may use Daraja Local: its access token, the request guard and the
// proof that a running copy is this account's.
package access

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

// NewToken makes a random access token.
func NewToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// TokenFile is where the local token is kept between runs.
func TokenFile(dataDir string) string { return filepath.Join(dataDir, "token") }

// KeptToken reads the token kept in dataDir, readable by its owner only, or saves a new one there.
// Another account on the machine can reach loopback, but not this file or the browser's cookie.
func KeptToken(dataDir string) (string, error) {
	path := TokenFile(dataDir)
	if data, err := os.ReadFile(path); err == nil {
		if t := strings.TrimSpace(string(data)); isToken(t) {
			return t, os.Chmod(path, 0o600)
		}
	}
	t, err := NewToken()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	_ = os.Remove(tmp) // WriteFile would keep an old file's looser mode
	if err := os.WriteFile(tmp, []byte(t+"\n"), 0o600); err != nil {
		return "", err
	}
	return t, os.Rename(tmp, path)
}

// ReadToken is the kept token, or "" when there is none yet.
func ReadToken(dataDir string) string {
	data, err := os.ReadFile(TokenFile(dataDir))
	if t := strings.TrimSpace(string(data)); err == nil && isToken(t) {
		return t
	}
	return ""
}

func isToken(s string) bool {
	_, err := hex.DecodeString(s)
	return len(s) == 64 && err == nil && strings.ToLower(s) == s
}

func equal(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
