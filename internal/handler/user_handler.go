package handler

import (
	"encoding/json"
	"net/http"
	"taskqueue/internal/config"
	"taskqueue/internal/service"
)

type UserHandler struct {
	UserService *service.UserService
	Cfg         *config.Config
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" || body.Password == "" {
		http.Error(w, "username and password required", http.StatusBadRequest)
		return
	}

	user, err := h.UserService.Register(r.Context(), body.Username, body.Password)

	if user == nil {
		if err == service.InternalError {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if err == service.UserNameAlreadyTaken {
			http.Error(w, "username already taken", http.StatusConflict)
			return
		}
	}

	respond(w, http.StatusCreated, toUserResponse(user))
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	token, err := h.UserService.Login(r.Context(), body.Username, body.Password, h.Cfg.JWTSecret)

	if len(token) == 0 {
		if err == service.InvalidCredentials {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		if err == service.InternalError {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	respond(w, http.StatusOK, toLoginResponse(body.Username, token))
}
