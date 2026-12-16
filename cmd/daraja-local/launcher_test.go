package main

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestDesktopEntryQuotesThePath(t *testing.T) {
	got := desktopEntry(`/home/a b/$x/daraja"local`, "/icons/daraja-local.png")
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
	if b, err := os.ReadFile(entry); err != nil || !strings.Contains(string(b), "Icon="+icon+"\n") {
		t.Errorf("entry %q: %v", b, err)
	}
	if b, err := os.ReadFile(icon); err != nil || !bytes.Equal(b, launcherIcon) {
		t.Errorf("icon: %v", err)
	}
}

func TestRefreshLauncherRewritesAnOldEntryOnly(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the apps menu entry is for Linux")
	}
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	entry, icon := launcherFiles()
	refreshLauncher() // no entry: nothing is added
	if _, err := os.Stat(entry); !os.IsNotExist(err) {
		t.Fatal("refresh added an entry nobody asked for")
	}
	writeUnder(entry, []byte("[Desktop Entry]\nIcon=daraja-local\n"))
	refreshLauncher()
	if b, _ := os.ReadFile(entry); !strings.Contains(string(b), "Icon="+icon+"\n") {
		t.Errorf("entry not refreshed:\n%s", b)
	}
}
