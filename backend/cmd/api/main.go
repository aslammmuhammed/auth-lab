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

	"github.com/gin-gonic/gin"
)

// main is the composition root. Phase 2 adds the RBAC pieces: role repo, admin
// stack, the seeder, and a requirePerm factory that turns a permission name into
// a RequirePermission middleware.
func main() {
	cfg := config.Load()

	db := database.Connect(cfg)
	database.Migrate(db)
	database.Seed(db, cfg.AdminEmail, cfg.AdminPassword) // idempotent RBAC seed

	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	// Repositories.
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// Auth stack.
	authSvc := service.NewAuthService(userRepo, roleRepo, tokenManager)
	authHandler := handler.NewAuthHandler(authSvc)
	authMW := middleware.RequireAuth(tokenManager)

	// requirePerm(p) -> middleware that 403s unless the caller holds p.
	// userRepo satisfies middleware.PermissionLoader (has GetPermissions).
	requirePerm := func(permission string) gin.HandlerFunc {
		return middleware.RequirePermission(userRepo, permission)
	}

	// Admin stack.
	adminSvc := service.NewAdminService(userRepo, roleRepo)
	adminHandler := handler.NewAdminHandler(adminSvc)

	// Task stack.
	taskSvc := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskSvc)

	r := router.New(taskHandler, authHandler, adminHandler, authMW, requirePerm)

	log.Printf("API listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
