package main

import (
	"context"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"taskqueue/internal/config"
	"taskqueue/internal/domain"
	kafkapkg "taskqueue/internal/kafka"
	"taskqueue/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config:", err)
	}

	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("db connect:", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Failed to close db: %v", err)
		}
	}()

	taskRepo := repository.NewTaskRepo(db)
	producer := kafkapkg.NewProducer(cfg.KafkaBroker, "tasks.pending")
	defer func() {
		if err := producer.Close(); err != nil {
			log.Printf("Failed to close producer: %v", err)
		}
	}()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	log.Println("scheduler started")

	for range ticker.C {
		runRetry(context.Background(), taskRepo, producer, cfg)
	}
}

func runRetry(ctx context.Context, taskRepo *repository.TaskRepo, producer *kafkapkg.Producer, cfg *config.Config) {
	tasks, err := taskRepo.FindStuck(ctx, cfg.StuckThreshold, cfg.MaxRetries)
	if err != nil {
		log.Println("scheduler find stuck error:", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	log.Printf("scheduler: re-enqueuing %d stuck tasks", len(tasks))

	for _, t := range tasks {
		if err := taskRepo.IncrementRetry(ctx, t.ID); err != nil {
			log.Printf("scheduler: increment retry for %s: %v", t.ID, err)
			continue
		}
		if err := taskRepo.UpdateStatus(ctx, t.ID, domain.StatusPending); err != nil {
			log.Printf("scheduler: reset status for %s: %v", t.ID, err)
			continue
		}
		if err := producer.Publish(ctx, domain.TaskMessage{TaskID: t.ID}); err != nil {
			log.Printf("scheduler: re-enqueue %s: %v", t.ID, err)
		} else {
			log.Printf("scheduler: re-enqueued task %s (retry %d)", t.ID, t.RetryCount+1)
		}
	}
}
