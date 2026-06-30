package main

import (
	"context"
	"encoding/json"
	"log"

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
	consumer := kafkapkg.NewConsumer(cfg.KafkaBroker, "tasks.completed", "notifier-group")
	defer func() {
		if err := consumer.Close(); err != nil {
			log.Printf("Failed to close consumer: %v", err)
		}
	}()

	log.Println("notifier started, waiting for completed tasks...")

	for {
		data, err := consumer.ReadMessage(context.Background())
		if err != nil {
			log.Println("read error:", err)
			continue
		}

		var msg domain.TaskMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Println("unmarshal error:", err)
			continue
		}

		task, err := taskRepo.GetByID(context.Background(), msg.TaskID)
		if err != nil {
			log.Printf("notifier: task %s not found: %v", msg.TaskID, err)
			continue
		}

		log.Printf("[NOTIFICATION] task %q (%s) finished with status: %s | created_by: %v",
			task.Title, task.ID, task.Status, task.CreatedBy)
	}
}
