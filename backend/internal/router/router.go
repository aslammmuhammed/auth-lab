package router

import (
	"net/http"
	"time"

	"auth-lab/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// New builds the HTTP engine and registers routes. In Phase 1 we'll add
// /api/auth/register + /api/auth/login here, and wrap /api/tasks in an auth
// middleware. In Phase 2 we'll add permission-checking middleware per route.
func New(taskHandler *handler.TaskHandler) *gin.Engine {
	r := gin.Default() // Logger + Recovery middleware

	// The React dev server runs on :5173 and calls the API cross-origin.
	// (We also set a Vite proxy, but CORS keeps direct calls working too.)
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
		tasks := api.Group("/tasks")
		{
			tasks.GET("", taskHandler.List)
			tasks.POST("", taskHandler.Create)
			tasks.PUT("/:id", taskHandler.Update)
			tasks.DELETE("/:id", taskHandler.Delete)
		}
	}

	return r
}
