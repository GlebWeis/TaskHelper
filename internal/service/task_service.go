package service

import (
	"context"
	"encoding/json"
	"log"
	"taskqueue/internal/auth"
	"taskqueue/internal/cache"
	"taskqueue/internal/domain"
	kafkapkg "taskqueue/internal/kafka"
	"taskqueue/internal/repository"
)

type TaskService struct {
	TaskRepo  *repository.TaskRepo
	TaskCache *cache.TaskCache
	Producer  *kafkapkg.Producer
}

func NewTaskService(userRepo *repository.TaskRepo, taskCache *cache.TaskCache, producer *kafkapkg.Producer) (userService *TaskService) {
	return &TaskService{TaskRepo: userRepo, TaskCache: taskCache, Producer: producer}
}

func (t *TaskService) CreateTask(ctx context.Context, title string, payload json.RawMessage, userId string) (*domain.Task, ErrorStatus) {
	exist, status := t.existByTitleAndPayload(ctx, title, string(payload))
	if status != Successful {
		return nil, status
	}

	if exist {
		return nil, TaskAlreadyExist
	}

	task, err := t.TaskRepo.Create(ctx, title, payload, userId)
	if err != nil {
		return nil, InternalError
	}

	if err := t.Producer.Publish(ctx, domain.TaskMessage{TaskID: task.ID}); err != nil {
		return nil, FailedToEnqueueTask
	}

	_ = t.TaskCache.Set(ctx, task)
	return task, Successful
}

func (taskService *TaskService) GetTasksByUser(ctx context.Context) ([]domain.Task, ErrorStatus) {
	claims := auth.ClaimsFromContext(ctx)
	tasks, err := taskService.TaskRepo.ListByUser(ctx, claims.UserID)
	if err != nil {
		return nil, InternalError
	}

	return tasks, Successful
}

func (taskService *TaskService) existByTitleAndPayload(ctx context.Context, title, payload string) (bool, ErrorStatus) {
	tasks, err := taskService.GetTasksByUser(ctx)
	if err != Successful {
		return false, err
	}
	for _, t := range tasks {
		if t.Title == title && string(t.Payload) == payload {
			return true, Successful
		}
	}

	return false, Successful
}

func (taskSercice *TaskService) GetTask(ctx context.Context, id string) (t *domain.Task, e ErrorStatus) {
	if task, _ := taskSercice.TaskCache.Get(ctx, id); task != nil {
		return task, Successful
	}

	task, err := taskSercice.TaskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, TaskNotFound
	}
	_ = taskSercice.TaskCache.Set(ctx, task)

	return task, Successful
}

func (taskService *TaskService) DeleteTask(ctx context.Context, id string, claims *auth.Claims) ErrorStatus {
	if err := taskService.TaskRepo.Delete(ctx, id, claims.UserID); err != nil {
		return InternalError
	}

	_ = taskService.TaskCache.Delete(ctx, id)

	return Successful
}

func (taskService *TaskService) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus) ErrorStatus {
	err := taskService.TaskRepo.UpdateStatus(ctx, id, status)
	if err != nil {
		log.Printf("UpdateStatus db error: %v", err)
		return InternalError
	}
	_ = taskService.TaskCache.Delete(ctx, id)
	log.Printf("UpdateStatus ok: id=%s status=%s", id, status)
	return Successful
}
