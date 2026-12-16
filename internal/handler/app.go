package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/knnedy/daraja-local/internal/lifecycle"
	"github.com/knnedy/daraja-local/internal/response"
)

type AppHandler struct {
	app     App // nil in development and source builds, where the page may not update or quit
	version string
}

func NewAppHandler(app App, version string) *AppHandler {
	return &AppHandler{app: app, version: version}
}

type progressResponse struct {
	Done  int64 `json:"done"`
	Total int64 `json:"total"`
}

type appResponse struct {
	Version    string            `json:"version"`
	Latest     string            `json:"latest,omitempty"`
	Update     bool              `json:"update"`
	CanInstall bool              `json:"canInstall"`
	Command    string            `json:"command,omitempty"`
	Check      bool              `json:"check"`
	CheckedAt  *time.Time        `json:"checkedAt,omitempty"`
	Checking   bool              `json:"checking,omitempty"`
	Progress   *progressResponse `json:"progress,omitempty"`
	Managed    bool              `json:"managed"`
}

func toAppResponse(s lifecycle.Status) appResponse {
	r := appResponse{Version: s.Version, Latest: s.Latest, Update: s.Update, CanInstall: s.CanInstall, Command: s.Command,
		Check: s.Check, CheckedAt: s.CheckedAt, Checking: s.Checking, Managed: true}
	if s.Progress != nil {
		r.Progress = &progressResponse{Done: s.Progress.Done, Total: s.Progress.Total}
	}
	return r
}

// Status handles GET /api/app.
func (h *AppHandler) Status(w http.ResponseWriter, r *http.Request) {
	if h.app == nil {
		response.JSON(w, http.StatusOK, appResponse{Version: h.version})
		return
	}
	response.JSON(w, http.StatusOK, toAppResponse(h.app.Status(r.Context())))
}

// Update handles POST /api/app/update; the emulator restarts once it answers.
func (h *AppHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.managed(w) {
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{}) // a slow download outlasts it
	switch err := h.app.Update(r.Context()); {
	case errors.Is(err, lifecycle.ErrUpdating), errors.Is(err, lifecycle.ErrStopping):
		response.Error(w, http.StatusConflict, err.Error())
	case err != nil:
		response.Error(w, http.StatusBadGateway, err.Error())
	default:
		response.JSON(w, http.StatusOK, map[string]bool{"restarting": true})
	}
}

type setChecksRequest struct {
	Check bool `json:"check"`
}

// SetChecks handles PUT /api/app/checks.
func (h *AppHandler) SetChecks(w http.ResponseWriter, r *http.Request) {
	if !h.managed(w) {
		return
	}
	var req setChecksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.app.SetCheck(req.Check); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.Status(w, r)
}

// Quit handles POST /api/app/quit; shutdown waits for this answer to go out.
func (h *AppHandler) Quit(w http.ResponseWriter, _ *http.Request) {
	if !h.managed(w) {
		return
	}
	h.app.Quit()
	response.JSON(w, http.StatusOK, map[string]bool{"stopped": true})
}

func (h *AppHandler) managed(w http.ResponseWriter) bool {
	if h.app == nil {
		response.Error(w, http.StatusNotFound, "this build can't update or quit itself from the dashboard")
		return false
	}
	return true
}
