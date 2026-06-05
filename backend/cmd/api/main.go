package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/marcovanlill/mongodb-demo/backend/internal/config"
	"github.com/marcovanlill/mongodb-demo/backend/internal/database"
	"github.com/marcovanlill/mongodb-demo/backend/internal/handler"
	"github.com/marcovanlill/mongodb-demo/backend/internal/repository"
	"github.com/marcovanlill/mongodb-demo/backend/internal/router"
	"github.com/marcovanlill/mongodb-demo/backend/internal/usecase"
)

func main() {
	// Load local env values for the demo, while still allowing sensible defaults.
	_ = godotenv.Load()

	cfg := config.Load()

	connectCtx, cancelConnect := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelConnect()

	client, db, err := database.ConnectMongo(connectCtx, cfg)
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}

	// Wire the application from the database layer upward:
	// repository -> use case -> handler -> router.
	studentRepository := repository.NewStudentRepository(db.Collection(cfg.CollectionName))
	studentUsecase := usecase.NewStudentUsecase(studentRepository)
	studentHandler := handler.NewStudentHandler(studentUsecase)
	app := router.SetupRouter(cfg, studentHandler)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("student management API running on http://localhost:%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	// Graceful shutdown keeps the demo neat and closes MongoDB cleanly.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	if err := client.Disconnect(shutdownCtx); err != nil {
		log.Printf("mongo disconnect error: %v", err)
	}
}
