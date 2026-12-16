package main

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestDesktopEntryQuotesThePath(t *testing.T) {
	got := desktopEntry(`/home/a b/$x/daraja"local`)
	want := `Exec=env DARAJA_LOCAL_FROM_MENU=1 "/home/a b/\\$x/daraja\\"local"`
	if !strings.Contains(got, want+"\n") {
		t.Fatalf("entry:\n%s\nwant line %s", got, want)
	}
}

func TestAddLauncherWritesTheEntryAndIcon(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the apps menu entry is for Linux")
	}
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out bytes.Buffer
	if code := runAddLauncher(&out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	entry, icon := launcherFiles()
	if b, err := os.ReadFile(entry); err != nil || !strings.Contains(string(b), "Icon=daraja-local") {
		t.Errorf("entry %q: %v", b, err)
	}
	if b, err := os.ReadFile(icon); err != nil || !bytes.Equal(b, launcherIcon) {
		t.Errorf("icon: %v", err)
	}
}
