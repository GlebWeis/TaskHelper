package handler

import (
	"taskqueue/internal/domain"
	"time"
)

type TaskResponse struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Payload   string `json:"payload"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type TaskListResponse struct {
	Tasks []TaskResponse `json:"tasks"`
	Total int            `json:"total"`
}

// a standard envelope for all responses
type APIResponse struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func toTaskResponse(t *domain.Task) TaskResponse {
	return TaskResponse{
		ID:        t.ID,
		Title:     t.Title,
		Payload:   string(t.Payload),
		Status:    string(t.Status),
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
	}
}

func toTaskListResponse(tasks []domain.Task) TaskListResponse {
	items := make([]TaskResponse, len(tasks))
	for i, t := range tasks {
		items[i] = toTaskResponse(&t)
	}
	return TaskListResponse{Tasks: items, Total: len(items)}
}

type UserResponse struct {
	ID       string `db:"id"            json:"id"`
	Username string `db:"username"      json:"username"`
}

type LoginResponse struct {
	Username string `json:"username"`
	Token    string `json:"token"`
}

func toUserResponse(u *domain.User) UserResponse {
	return UserResponse{
		ID:       u.ID,
		Username: u.Username,
	}
}

func toLoginResponse(userName, token string) LoginResponse {
	return LoginResponse{
		Username: userName,
		Token:    token,
	}
}
