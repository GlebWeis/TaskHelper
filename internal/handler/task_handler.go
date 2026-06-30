package handler

import (
	"encoding/json"
	"net/http"
	"taskqueue/internal/auth"
	"taskqueue/internal/domain"
	"taskqueue/internal/service"

	"github.com/go-chi/chi/v5"
)

type TaskHandler struct {
	TaskService *service.TaskService
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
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

	task, err := h.TaskService.CreateTask(r.Context(), body.Title, payload, claims.UserID)

	if err != service.Successful {
		if err == service.InternalError {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if err == service.FailedToEnqueueTask {
			http.Error(w, "failed to enqueue task", http.StatusInternalServerError)
			return
		}
		if err == service.TaskAlreadyExist {
			http.Error(w, "duplicate task", http.StatusInternalServerError)
			return
		}
	}

	respond(w, http.StatusCreated, toTaskResponse(task))
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.TaskService.GetTasksByUser(r.Context())
	//token := r.Header.Get("Bearer")
	if err != service.Successful {
		if err == service.InternalError {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	respond(w, http.StatusOK, toTaskListResponse(tasks))
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	task, err := h.TaskService.GetTask(r.Context(), id)

	if err != service.Successful {
		if err == service.TaskNotFound {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
	}

	respond(w, http.StatusOK, toTaskResponse(task))
}

func (h *TaskHandler) CancelTask(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	id := chi.URLParam(r, "id")

	err := h.TaskService.DeleteTask(r.Context(), id, claims)

	if err != service.Successful {
		if err == service.InternalError {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	respond(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (h *TaskHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var body struct {
		Status domain.TaskStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Status == "" {
		http.Error(w, "status required", http.StatusBadRequest)
		return
	}

	if err := h.TaskService.UpdateStatus(r.Context(), id, body.Status); err != service.Successful {
		http.Error(w, "failed to update status", http.StatusInternalServerError)
		return
	}

	respond(w, http.StatusOK, map[string]string{"status": string(body.Status)})
}
