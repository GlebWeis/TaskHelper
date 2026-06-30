package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"taskqueue/internal/auth"
	"taskqueue/internal/cache"
	"taskqueue/internal/config"
	"taskqueue/internal/domain"
	kafkapkg "taskqueue/internal/kafka"
	"taskqueue/internal/repository"
)

type Handlers struct {
	UserRepo  *repository.UserRepo
	TaskRepo  *repository.TaskRepo
	TaskCache *cache.TaskCache
	Producer  *kafkapkg.Producer
	Cfg       *config.Config
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" || body.Password == "" {
		http.Error(w, "username and password required", http.StatusBadRequest)
		return
	}
	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	user, err := h.UserRepo.Create(r.Context(), body.Username, hash)
	if err != nil {
		http.Error(w, "username already taken", http.StatusConflict)
		return
	}
	respond(w, http.StatusCreated, user)
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	user, err := h.UserRepo.GetByUsername(r.Context(), body.Username)
	if err != nil || !auth.CheckPassword(user.PasswordHash, body.Password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token, err := auth.GenerateToken(user.ID, user.Username, h.Cfg.JWTSecret)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]string{"token": token})
}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())

	var body struct {
		Title   string          `json:"title"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" {
		http.Error(w, "title required", http.StatusBadRequest)
		return
	}

	payload := body.Payload
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}

	task, err := h.TaskRepo.Create(r.Context(), body.Title, payload, claims.UserID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := h.Producer.Publish(r.Context(), domain.TaskMessage{TaskID: task.ID}); err != nil {
		http.Error(w, "failed to enqueue task", http.StatusInternalServerError)
		return
	}

	_ = h.TaskCache.Set(r.Context(), task)
	respond(w, http.StatusCreated, task)
}

func (h *Handlers) ListTasks(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	tasks, err := h.TaskRepo.ListByUser(r.Context(), claims.UserID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if task, _ := h.TaskCache.Get(r.Context(), id); task != nil {
		respond(w, http.StatusOK, task)
		return
	}

	task, err := h.TaskRepo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	_ = h.TaskCache.Set(r.Context(), task)
	respond(w, http.StatusOK, task)
}

func (h *Handlers) CancelTask(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	id := chi.URLParam(r, "id")

	if err := h.TaskRepo.CancelPending(r.Context(), id, claims.UserID); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	_ = h.TaskCache.Delete(r.Context(), id)
	respond(w, http.StatusOK, map[string]string{"status": "cancelled"})
}
