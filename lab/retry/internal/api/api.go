// Package api is the HTTP layer: JSON in, JSON out, status codes mapped from core outcomes.
// See API.md for the contract the Svelte playground relies on.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"retrylab/internal/core"
)

type Handler struct {
	svc    *core.Service
	logger *slog.Logger
}

func New(svc *core.Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// Routes registers the endpoints on mux.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("POST /retry/v1/sessions", h.newSession)
	mux.HandleFunc("POST /retry/v1/sessions/{id}/payments", h.pay)
	mux.HandleFunc("GET /retry/v1/sessions/{id}", h.summary)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "awake"})
}

func (h *Handler) newSession(w http.ResponseWriter, r *http.Request) {
	id, err := h.svc.NewSession(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"session_id": id})
}

type payBody struct {
	Amount int64   `json:"amount"`
	Chaos  float64 `json:"chaos"`
}

func (h *Handler) pay(w http.ResponseWriter, r *http.Request) {
	var body payBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if len(key) > 128 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "key_too_long"})
		return
	}
	res, err := h.svc.Pay(r.Context(), core.PayRequest{
		SessionID:      r.PathValue("id"),
		IdempotencyKey: key,
		Amount:         body.Amount,
		Chaos:          body.Chaos,
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	switch res.Outcome {
	case core.RequestLost:
		// Pretend the request never arrived: no body worth reading.
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "request_lost"})
	case core.ReplyLost:
		// The work happened, but the client "never hears back".
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": "reply_lost"})
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"status":    "charged",
			"charge_id": res.ChargeID,
			"replayed":  res.Outcome == core.Replayed,
		})
	}
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	sum, err := h.svc.Summary(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"charges": sum.Charges, "attempts": sum.Attempts})
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, core.ErrNoSession):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no_session"})
	case errors.Is(err, core.ErrBadRequest):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
	default:
		h.logger.Error("internal error", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
