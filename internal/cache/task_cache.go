package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"taskqueue/internal/domain"

	"github.com/redis/go-redis/v9"
)

const taskTTL = 5 * time.Minute

type TaskCache struct {
	rdb *redis.Client
}

func NewTaskCache(addr string) *TaskCache {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	return &TaskCache{rdb: rdb}
}

func (c *TaskCache) Set(ctx context.Context, task *domain.Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, taskKey(task.ID), data, taskTTL).Err()
}

func (c *TaskCache) Get(ctx context.Context, id string) (*domain.Task, error) {
	data, err := c.rdb.Get(ctx, taskKey(id)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t domain.Task
	return &t, json.Unmarshal(data, &t)
}

func (c *TaskCache) Delete(ctx context.Context, id string) error {
	return c.rdb.Del(ctx, taskKey(id)).Err()
}

func (c *TaskCache) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func taskKey(id string) string {
	return fmt.Sprintf("task:%s", id)
}
