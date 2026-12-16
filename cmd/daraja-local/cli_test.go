package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFlags(t *testing.T) {
	var out bytes.Buffer
	o, _, ok := parseFlags([]string{"-port", "9000", "--data-dir", "/tmp/x", "-browser=false"}, &out)
	if !ok || o.port != "9000" || o.dataDir != "/tmp/x" || o.browser {
		t.Fatalf("got %+v ok %v: %s", o, ok, out.String())
	}
	if o, _, _ := parseFlags(nil, &out); !o.browser {
		t.Error("the browser should open by default")
	}
	if _, code, ok := parseFlags([]string{"-h"}, &out); ok || code != 0 || !strings.Contains(out.String(), "daraja-local quit") {
		t.Errorf("-h: ok %v code %d", ok, code)
	}
	if _, code, ok := parseFlags([]string{"-nope"}, &out); ok || code != 2 {
		t.Errorf("unknown flag: ok %v code %d", ok, code)
	}
	if _, code, ok := parseFlags([]string{"stray"}, &out); ok || code != 2 {
		t.Errorf("stray argument: ok %v code %d", ok, code)
	}
}

func TestUninstall(t *testing.T) {
	t.Setenv("DARAJA_LOCAL_PORT", "1") // nothing to quit
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	for _, c := range []struct {
		answer   string
		keepData bool
	}{{"y\n", false}, {"\n", true}} {
		dir := t.TempDir()
		exe, data := filepath.Join(dir, "daraja-local"), filepath.Join(dir, "data")
		os.WriteFile(exe, nil, 0o755)
		os.MkdirAll(data, 0o755)
		var out bytes.Buffer
		code := runUninstall(uninstaller{in: strings.NewReader(c.answer), out: &out, exe: exe, dataDir: data, removeExe: os.Remove})
		if code != 0 {
			t.Fatalf("answer %q: exit %d: %s", c.answer, code, out.String())
		}
		if _, err := os.Stat(exe); !os.IsNotExist(err) {
			t.Errorf("answer %q: binary still there", c.answer)
		}
		if _, err := os.Stat(data); (err == nil) != c.keepData {
			t.Errorf("answer %q: data kept = %v, want %v", c.answer, err == nil, c.keepData)
		}
	}
}

func TestUninstallRefusesSudo(t *testing.T) {
	var out bytes.Buffer
	if code := runUninstall(uninstaller{out: &out, underSudo: true}); code != 1 || !strings.Contains(out.String(), "without sudo") {
		t.Errorf("exit %d: %s", code, out.String())
	}
}
