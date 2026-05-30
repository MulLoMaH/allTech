package user_http_transport

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.uber.org/zap"
)

func (h *UserHTTPTransport) GetUser(w http.ResponseWriter, r *http.Request) {
	userFullName := r.URL.Query().Get("full_name")
	if userFullName == "" {
		h.logger.Debug(
			"error get user",
			zap.Error(errors.New("no query params")),
		)
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, "full name is empty", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetUser(r.Context(), userFullName, h.logger)
	if err != nil {
		h.logger.Debug(
			"error get user",
			zap.Error(err),
		)
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		h.logger.Debug(
			"error to user response",
			zap.Error(err),
		)
		return
	}
}
