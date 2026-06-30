package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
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
	consumer := kafkapkg.NewConsumer(cfg.KafkaBroker, "tasks.pending", "worker-group")
	defer func() {
		if err := consumer.Close(); err != nil {
			log.Printf("Failed to close consumer: %v", err)
		}
	}()

	completedProducer := kafkapkg.NewProducer(cfg.KafkaBroker, "tasks.completed")
	defer func() {
		if err := completedProducer.Close(); err != nil {
			log.Printf("Failed to close producer: %v", err)
		}
	}()

	log.Println("worker started, waiting for tasks...")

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

		log.Printf("processing task %s", msg.TaskID)

		if err := taskRepo.MarkProcessing(context.Background(), msg.TaskID); err != nil {
			log.Println("mark processing error:", err)
			continue
		}

		// mock work: sleep 1-3s, 20% random failure
		time.Sleep(time.Duration(1+rand.Intn(3)) * time.Second)

		var finalStatus domain.TaskStatus
		if rand.Float32() < 0.2 {
			finalStatus = domain.StatusFailed
			log.Printf("task %s FAILED (random)", msg.TaskID)
		} else {
			finalStatus = domain.StatusDone
			log.Printf("task %s DONE", msg.TaskID)
		}

		if err := taskRepo.MarkCompleted(context.Background(), msg.TaskID, finalStatus); err != nil {
			log.Println("mark completed error:", err)
		}

		if err := completedProducer.Publish(context.Background(), domain.TaskMessage{TaskID: msg.TaskID}); err != nil {
			log.Println("publish completed error:", err)
		}
	}
}
