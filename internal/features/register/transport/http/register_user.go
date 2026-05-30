package user_http_transport

import (
	"encoding/json"
	"net/http"
	core_domain_user "solo/internal/core/domain"
	"time"

	"go.uber.org/zap"
)

type UserDTORequest struct {
	FullName     string `json:"full_name"`
	Login        string `json:"login"`
	PasswordHash string `json:"password_hash"`
}

type UserDTOResponse struct {
	Id        int       `json:"id"`
	FullName  string    `json:"full_name"`
	Login     string    `json:"login"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *UserHTTPTransport) Register(w http.ResponseWriter, r *http.Request) {
	var userRequest UserDTORequest
	if err := json.NewDecoder(r.Body).Decode(&userRequest); err != nil {
		//err no correctly
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	domainUser := fromDTORequest(userRequest)

	domainUserResponse, err := h.userService.Register(r.Context(), domainUser, h.logger)
	if err != nil {
		//err no correctly
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	transportUserResponse := fromDTOResponse(domainUserResponse.Id,
		domainUserResponse.FullName,
		domainUserResponse.Login,
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(transportUserResponse); err != nil {
		h.logger.Debug(
			"error to user response",
			zap.Error(err),
		)
		return
	}
}

func fromDTORequest(dto UserDTORequest) core_domain_user.User {
	return core_domain_user.NewUserUninitialized(
		dto.FullName,
		dto.Login,
		dto.PasswordHash,
	)
}

func fromDTOResponse(id int, fullName string, login string) UserDTOResponse {
	return UserDTOResponse{
		Id:       id,
		FullName: fullName,
		Login:    login,
	}
}
