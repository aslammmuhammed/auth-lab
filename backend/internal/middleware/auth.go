// Package middleware holds gin middleware. RequireAuth is the gatekeeper we
// left a slot for in Phase 0's router: it runs BEFORE a protected handler and
// either attaches the authenticated user id to the context or aborts with 401.
package middleware

import (
	"net/http"
	"strings"

	"auth-lab/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// contextUserIDKey is unexported so only this package writes it; handlers read
// it through the CurrentUserID helper below.
const contextUserIDKey = "userID"

func RequireAuth(tm *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Expect: "Authorization: Bearer <token>"
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or malformed Authorization header"})
			return
		}

		userID, err := tm.Parse(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		// Hand the identity down to the handler via the request context.
		c.Set(contextUserIDKey, userID)
		c.Next()
	}
}

// CurrentUserID reads the id that RequireAuth stored. `ok` is false if it's
// called on a route that wasn't wrapped in RequireAuth.
func CurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	v, exists := c.Get(contextUserIDKey)
	if !exists {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}
