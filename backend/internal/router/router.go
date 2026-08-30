package router

import (
	"net/http"
	"time"

	"auth-lab/internal/handler"
	"auth-lab/internal/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// New builds the HTTP engine and registers routes.
//
//   - authMW      = RequireAuth (401 if the JWT is missing/invalid)
//   - requirePerm = a factory: requirePerm("task:delete") returns a
//     RequirePermission middleware (403 if the user lacks that permission)
//
// Both are built in main and passed in, so the router stays ignorant of the
// TokenManager and the permission loader.
func New(
	taskHandler *handler.TaskHandler,
	authHandler *handler.AuthHandler,
	adminHandler *handler.AdminHandler,
	authMW gin.HandlerFunc,
	requirePerm func(permission string) gin.HandlerFunc,
) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		// Public — you can't require a token to GET a token.
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.GET("/me", authMW, authHandler.Me)
		}

		// Protected + per-action permission. The chain per route is:
		//   authMW (401?) -> requirePerm (403?) -> handler
		// A viewer (task:read only) gets 200 on GET but 403 on POST/PUT/DELETE.
		tasks := api.Group("/tasks", authMW)
		{
			tasks.GET("", requirePerm(models.PermTaskRead), taskHandler.List)
			tasks.POST("", requirePerm(models.PermTaskCreate), taskHandler.Create)
			tasks.PUT("/:id", requirePerm(models.PermTaskUpdate), taskHandler.Update)
			tasks.DELETE("/:id", requirePerm(models.PermTaskDelete), taskHandler.Delete)
		}

		// Admin-only. Members/viewers hold neither permission -> 403.
		admin := api.Group("/admin", authMW)
		{
			admin.GET("/users", requirePerm(models.PermUserRead), adminHandler.ListUsers)
			admin.POST("/users/:id/roles", requirePerm(models.PermUserManage), adminHandler.AssignRole)
			admin.DELETE("/users/:id/roles/:role", requirePerm(models.PermUserManage), adminHandler.RemoveRole)
		}
	}

	return r
}
