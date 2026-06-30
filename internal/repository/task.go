package repository

import (
	"context"
	"time"

	"taskqueue/internal/domain"

	"github.com/jmoiron/sqlx"
)

type TaskRepo struct {
	db *sqlx.DB
}

func NewTaskRepo(db *sqlx.DB) *TaskRepo {
	return &TaskRepo{db: db}
}

func (r *TaskRepo) Create(ctx context.Context, title string, payload []byte, userID string) (*domain.Task, error) {
	var t domain.Task
	err := r.db.QueryRowxContext(ctx,
		`INSERT INTO tasks (title, payload, created_by)
		 VALUES ($1, $2, $3)
		 RETURNING id, title, payload, status, retry_count, created_by, created_at, updated_at, started_at, completed_at`,
		title, payload, userID,
	).StructScan(&t)
	return &t, err
}

func (r *TaskRepo) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	var t domain.Task
	err := r.db.QueryRowxContext(ctx,
		`SELECT id, title, payload, status, retry_count, created_by, created_at, updated_at, started_at, completed_at
		 FROM tasks WHERE id = $1`, id,
	).StructScan(&t)
	return &t, err
}

func (r *TaskRepo) ListByUser(ctx context.Context, userID string) ([]domain.Task, error) {
	tasks := make([]domain.Task, 0)
	err := r.db.SelectContext(ctx, &tasks,
		`SELECT id, title, payload, status, retry_count, created_by, created_at, updated_at, started_at, completed_at
		 FROM tasks WHERE created_by = $1 ORDER BY created_at DESC`, userID,
	)
	return tasks, err
}

func (r *TaskRepo) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = $1, updated_at = now() WHERE id = $2`,
		status, id,
	)
	return err
}

func (r *TaskRepo) MarkProcessing(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = 'processing', started_at = now(), updated_at = now() WHERE id = $1`,
		id,
	)
	return err
}

func (r *TaskRepo) MarkCompleted(ctx context.Context, id string, status domain.TaskStatus) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = $1, completed_at = now(), updated_at = now() WHERE id = $2`,
		status, id,
	)
	return err
}

func (r *TaskRepo) CancelPending(ctx context.Context, id, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = 'failed', updated_at = now()
		 WHERE id = $1 AND created_by = $2 AND status = 'pending'`,
		id, userID,
	)
	return err
}

func (r *TaskRepo) Delete(ctx context.Context, taskID, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks WHERE id = $1 AND created_by = $2`,
		taskID, userID,
	)
	return err
}

func (r *TaskRepo) IncrementRetry(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET retry_count = retry_count + 1, updated_at = now() WHERE id = $1`,
		id,
	)
	return err
}

// FindStuck returns tasks stuck in pending/processing longer than threshold minutes.
func (r *TaskRepo) FindStuck(ctx context.Context, thresholdMinutes, maxRetries int) ([]domain.Task, error) {
	cutoff := time.Now().Add(-time.Duration(thresholdMinutes) * time.Minute)
	var tasks []domain.Task
	err := r.db.SelectContext(ctx, &tasks,
		`SELECT id, title, payload, status, retry_count, created_by, created_at, updated_at, started_at, completed_at
		 FROM tasks
		 WHERE status IN ('pending', 'processing')
		   AND updated_at < $1
		   AND retry_count < $2`,
		cutoff, maxRetries,
	)
	return tasks, err
}
