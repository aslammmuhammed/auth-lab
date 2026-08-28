package main

import (
	"log"

	"auth-lab/internal/auth"
	"auth-lab/internal/config"
	"auth-lab/internal/database"
	"auth-lab/internal/handler"
	"auth-lab/internal/middleware"
	"auth-lab/internal/repository"
	"auth-lab/internal/router"
	"auth-lab/internal/service"
)

// main is the composition root: the ONE place where concrete layers are wired
// together. Phase 1 adds the auth stack (token manager, user repo, auth service,
// auth handler, auth middleware) alongside the existing task stack.
func main() {
	cfg := config.Load()

	db := database.Connect(cfg)
	database.Migrate(db)

	// Shared auth primitive: signs and verifies JWTs.
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	// Auth stack.
	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, tokenManager)
	authHandler := handler.NewAuthHandler(authSvc)
	authMW := middleware.RequireAuth(tokenManager)

	// Task stack.
	taskRepo := repository.NewTaskRepository(db)
	taskSvc := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskSvc)

	r := router.New(taskHandler, authHandler, authMW)

	log.Printf("API listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
