package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/knnedy/daraja-local/internal/lifecycle"
)

type fakeApp struct {
	status   lifecycle.Status
	err      error
	check    *bool
	quitting bool
}

func (f *fakeApp) Status(context.Context) lifecycle.Status { return f.status }
func (f *fakeApp) Update(context.Context) error            { return f.err }
func (f *fakeApp) SetCheck(on bool) error                  { f.check = &on; return nil }
func (f *fakeApp) Quit()                                   { f.quitting = true }

func call(h http.HandlerFunc, method, body string) (int, map[string]any) {
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(method, "/api/app", strings.NewReader(body)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestAppStatusWithoutAManagerShowsOnlyTheVersion(t *testing.T) {
	h := NewAppHandler(nil, "0.3.0")
	if code, body := call(h.Status, http.MethodGet, ""); code != 200 || body["version"] != "0.3.0" || body["managed"] != false {
		t.Fatalf("got %d %v", code, body)
	}
	for _, mutate := range []http.HandlerFunc{h.Update, h.Quit, h.SetChecks} {
		if code, _ := call(mutate, http.MethodPost, `{"check":true}`); code != http.StatusNotFound {
			t.Errorf("unmanaged mutation answered %d, want 404", code)
		}
	}
}

func TestAppStatusReportsAnUpdate(t *testing.T) {
	app := &fakeApp{status: lifecycle.Status{Version: "0.2.0", Latest: "0.3.0", Update: true, CanInstall: true, Check: true,
		Progress: &lifecycle.Progress{Done: 5, Total: 10}}}
	_, body := call(NewAppHandler(app, "0.2.0").Status, http.MethodGet, "")
	if body["latest"] != "0.3.0" || body["update"] != true || body["canInstall"] != true || body["managed"] != true {
		t.Fatalf("body %v", body)
	}
	if p, _ := body["progress"].(map[string]any); p["done"] != float64(5) || p["total"] != float64(10) {
		t.Errorf("progress %v", body["progress"])
	}
}

func TestAppUpdateMapsErrors(t *testing.T) {
	for _, c := range []struct {
		err  error
		want int
	}{{nil, 200}, {lifecycle.ErrUpdating, 409}, {errors.New("offline"), 502}} {
		if code, _ := call(NewAppHandler(&fakeApp{err: c.err}, "0.2.0").Update, http.MethodPost, ""); code != c.want {
			t.Errorf("error %v answered %d, want %d", c.err, code, c.want)
		}
	}
}

func TestAppChecksAndQuit(t *testing.T) {
	app := &fakeApp{}
	h := NewAppHandler(app, "0.2.0")
	if code, _ := call(h.SetChecks, http.MethodPut, `{"check":false}`); code != 200 || app.check == nil || *app.check {
		t.Fatalf("SetChecks answered %d, check %v", code, app.check)
	}
	if code, _ := call(h.Quit, http.MethodPost, ""); code != 200 || !app.quitting {
		t.Fatalf("Quit answered %d, quitting %v", code, app.quitting)
	}
}
