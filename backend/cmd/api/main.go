package main

import (
	"log"

	"auth-lab/internal/config"
	"auth-lab/internal/database"
	"auth-lab/internal/handler"
	"auth-lab/internal/repository"
	"auth-lab/internal/router"
	"auth-lab/internal/service"
)

// main is the composition root: this is the ONE place where we wire the
// concrete layers together (repo -> service -> handler -> router). Every other
// package depends only on the layer directly below it, never above. Keeping the
// wiring here means Phase 1 (auth) just adds more wiring, not a rewrite.
func main() {
	cfg := config.Load()

	db := database.Connect(cfg)
	database.Migrate(db)

	// Dependency wiring, bottom-up.
	taskRepo := repository.NewTaskRepository(db)
	taskSvc := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskSvc)

	r := router.New(taskHandler)

	log.Printf("API listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
