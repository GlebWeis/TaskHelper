package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"taskqueue/internal/auth"
	"taskqueue/internal/cache"
	"taskqueue/internal/config"
	"taskqueue/internal/handler"
	kafkapkg "taskqueue/internal/kafka"
	"taskqueue/internal/repository"
	"taskqueue/internal/service"
)

func main() {

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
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
			log.Printf("Failed to close DB: %v", err)
		}
	}()

	runMigrations(db.DB, cfg.DatabaseURL)

	taskCache := cache.NewTaskCache(cfg.RedisAddr)
	producer := kafkapkg.NewProducer(cfg.KafkaBroker, "tasks.pending")
	defer func() {
		if err := producer.Close(); err != nil {
			log.Printf("Failed to close producer %v", err)
		}
	}()

	userRepo := repository.NewUserRepo(db)
	taskRepo := repository.NewTaskRepo(db)

	userService := service.NewUserService(userRepo)
	taskService := service.NewTaskService(taskRepo, taskCache, producer)

	userHandler := &handler.UserHandler{UserService: userService, Cfg: cfg}
	taskHandler := &handler.TaskHandler{TaskService: taskService}

	/*h := &handler.Handlers{
		UserRepo:  userRepo,
		TaskRepo:  taskRepo,
		TaskCache: taskCache,
		Producer:  producer,
		Cfg:       cfg,
	}*/

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/auth/register", userHandler.Register)
	r.Post("/auth/login", userHandler.Login)

	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(cfg.JWTSecret))
		r.Post("/tasks", taskHandler.CreateTask)
		r.Post("/tasks/{id}", taskHandler.UpdateStatus)
		r.Get("/tasks", taskHandler.ListTasks)
		r.Get("/tasks/{id}", taskHandler.GetTask)
		r.Delete("/tasks/{id}", taskHandler.CancelTask)
	})

	log.Printf("API listening on :%s", cfg.APIPort)
	return http.ListenAndServe(":"+cfg.APIPort, r)
}

func runMigrations(db *sql.DB, _ string) {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatal("migrate driver:", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://migrations", "postgres", driver)
	if err != nil {
		log.Fatal("migrate init:", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal("migrate up:", err)
	}
	log.Println("migrations applied")
}
