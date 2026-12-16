package access

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"time"
)

// RunningPath answers whether this is the account's Daraja Local, without the token crossing the wire.
const RunningPath = "/running"

// Running reports whether the server at addr is this account's Daraja Local: it must prove it
// holds token, which is never sent, since anything may hold the port.
func Running(ctx context.Context, addr, token string) bool {
	if token == "" {
		return false
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return false
	}
	nonce := hex.EncodeToString(buf)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for _, scheme := range []string{"http", "https"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, scheme+"://"+addr+RunningPath+"?nonce="+nonce, nil)
		if err != nil {
			return false
		}
		// The proof, not the certificate, is what identifies the server.
		client := http.Client{Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
		res, err := client.Do(req)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, 128))
		res.Body.Close()
		if err == nil && res.StatusCode == http.StatusOK && equal(string(body), proof(token, addr, nonce)) {
			return true
		}
	}
	return false
}

// proof covers the port, so a stranger on another one can't pass on the real server's answer.
func proof(token, addr, nonce string) string {
	_, port, _ := net.SplitHostPort(addr)
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("daraja-local running " + port + " " + nonce))
	return hex.EncodeToString(mac.Sum(nil))
}
