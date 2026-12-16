package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/knnedy/daraja-local/internal/access"
	"github.com/knnedy/daraja-local/internal/config"
)

// runQuit stops the Daraja Local running on this machine and waits until it is gone.
func runQuit(ctx context.Context, out io.Writer, args []string) int {
	fs := flag.NewFlagSet("quit", flag.ContinueOnError)
	fs.SetOutput(out)
	port := fs.String("port", "", "port it runs on (default 7060)")
	dir := fs.String("data-dir", "", "its -data-dir, which holds its access token (default ~/.daraja-local)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dataDir, err := config.ResolveDataDir(*dir)
	if err != nil {
		fmt.Fprintln(out, "daraja-local:", err)
		return 1
	}
	addr := preferredAddr(*port)
	if !runningAt(ctx, addr, dataDir) {
		fmt.Fprintln(out, "Daraja Local is not running at http://"+addr)
		return 0
	}
	if err := askToQuit(ctx, addr, dataDir); err != nil {
		fmt.Fprintln(out, "Could not stop Daraja Local:", err)
		return 1
	}
	for range 100 {
		if !runningAt(ctx, addr, dataDir) {
			fmt.Fprintln(out, "Daraja Local stopped")
			return 0
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Fprintln(out, "Daraja Local is still stopping; callbacks may be finishing")
	return 1
}

func askToQuit(ctx context.Context, addr, dataDir string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/api/app/quit", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+access.ReadToken(dataDir))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("it answered %s (a development build can only be stopped from its terminal)", res.Status)
	}
	return nil
}
