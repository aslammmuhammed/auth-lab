package router

import (
	"net/http"
	"time"

	"auth-lab/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// New builds the HTTP engine and registers routes. authMW is the RequireAuth
// middleware, built in main and passed in so the router doesn't need to know
// about the TokenManager.
func New(taskHandler *handler.TaskHandler, authHandler *handler.AuthHandler, authMW gin.HandlerFunc) *gin.Engine {
	r := gin.Default() // Logger + Recovery middleware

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
		// Public auth endpoints — you can't require a token to GET a token.
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.GET("/me", authMW, authHandler.Me) // this one IS protected
		}

		// Protected: applying authMW to the group means every task route runs
		// through RequireAuth first. This single line is the payoff of the
		// layering — the task handlers didn't need to learn anything about JWTs.
		tasks := api.Group("/tasks", authMW)
		{
			tasks.GET("", taskHandler.List)
			tasks.POST("", taskHandler.Create)
			tasks.PUT("/:id", taskHandler.Update)
			tasks.DELETE("/:id", taskHandler.Delete)
		}
	}

	return r
}
