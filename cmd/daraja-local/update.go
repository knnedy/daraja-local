package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/knnedy/daraja-local/internal/selfupdate"
)

// executable is the path of the running binary, symlinks resolved.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func asAdmin(command string) string {
	if runtime.GOOS == "windows" {
		return "run `daraja-local " + command + "` from a terminal opened as administrator"
	}
	return "run: sudo daraja-local " + command
}

func runUpdate(ctx context.Context, out io.Writer, u selfupdate.Updater) int {
	exe, err := executable()
	if err != nil {
		fmt.Fprintln(out, "Could not find the running binary:", err)
		return 1
	}
	fmt.Fprintln(out, "Checking for a newer Daraja Local…")
	res, err := u.Update(ctx, Version, exe)
	switch {
	case errors.Is(err, selfupdate.ErrNeedsAdmin):
		fmt.Fprintf(out, "Daraja Local %s is out, but %s needs administrator rights to change; %s\n", res.To, exe, asAdmin("update"))
		return 1
	case err != nil:
		fmt.Fprintln(out, "Update failed:", err)
		return 1
	case !res.Updated:
		fmt.Fprintf(out, "Daraja Local %s is the latest version.\n", res.To)
	default:
		fmt.Fprintf(out, "Updated Daraja Local %s → %s. Restart it if it is running.\n", res.From, res.To)
	}
	return 0
}
