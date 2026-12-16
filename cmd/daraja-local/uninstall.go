package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type uninstaller struct {
	in        io.Reader
	out       io.Writer
	exe       string
	dataDir   string
	removeExe func(exe string) error
	underSudo bool // sudo would point ~ at root's home, not the user's
}

func runUninstall(u uninstaller) int {
	if u.underSudo {
		fmt.Fprintln(u.out, "Run `daraja-local uninstall` without sudo: it deletes your own projects, then says how to remove the binary.")
		return 1
	}
	if addr := preferredAddr(""); runningAt(context.Background(), addr, u.dataDir) {
		_ = askToQuit(context.Background(), addr, u.dataDir)
	}
	fmt.Fprintf(u.out, "This removes Daraja Local (%s).\nAlso delete your projects and request log in %s? [y/N] ", u.exe, u.dataDir)
	answer, _ := bufio.NewReader(u.in).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a == "y" || a == "yes" {
		if err := os.RemoveAll(u.dataDir); err != nil {
			fmt.Fprintln(u.out, "\nStopped, and kept the binary:", err)
			return 1
		}
		fmt.Fprintln(u.out, "Deleted your projects and request log.")
	} else {
		fmt.Fprintln(u.out, "Kept your projects in", u.dataDir)
	}

	removeLauncher()
	err := u.removeExe(u.exe)
	switch {
	case errors.Is(err, fs.ErrPermission) && runtime.GOOS == "windows":
		fmt.Fprintf(u.out, "Finish from a terminal opened as administrator: del \"%s\"\n", u.exe)
		return 1
	case errors.Is(err, fs.ErrPermission):
		fmt.Fprintf(u.out, "Finish with: sudo rm %s\n", u.exe)
		return 1
	case err != nil:
		fmt.Fprintln(u.out, "Could not remove the binary:", err)
		return 1
	}
	fmt.Fprintln(u.out, "Daraja Local is uninstalled.")
	return 0
}

// removeExe deletes the running binary. Windows won't delete a running program but renames it;
// a shell started now deletes it once this process has exited.
func removeExe(exe string) error {
	if runtime.GOOS != "windows" {
		return os.Remove(exe)
	}
	old := exe + ".old"
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	return exec.Command("cmd", "/C", `ping -n 3 127.0.0.1 >nul & del /f /q "`+old+`"`).Start()
}

// removeLauncher takes the apps menu entry away, where there is one.
func removeLauncher() {
	if runtime.GOOS != "linux" {
		return
	}
	entry, icon := launcherFiles()
	_ = os.Remove(entry)
	_ = os.Remove(icon)
}

// underSudo reports a root process started by sudo for another user.
func underSudo() bool { return os.Geteuid() == 0 && os.Getenv("SUDO_USER") != "" }
