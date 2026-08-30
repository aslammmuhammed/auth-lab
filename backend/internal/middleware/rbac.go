package middleware

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PermissionLoader is the ONE thing RequirePermission needs from the outside:
// given a user id, return their permission names. Defining the interface HERE
// (the consumer) rather than importing the repository is dependency inversion —
// the middleware depends on a tiny contract, and *UserRepository happens to
// satisfy it. Keeps middleware from importing repository.
type PermissionLoader interface {
	GetPermissions(userID uuid.UUID) ([]string, error)
}

// RequirePermission gates a route on a single permission. It MUST run after
// RequireAuth, because it reads the userID that RequireAuth put on the context.
//
// This is the 401-vs-403 distinction in code:
//   - RequireAuth  -> 401 (we don't know who you are)
//   - RequirePermission -> 403 (we know who you are, you're just not allowed)
func RequirePermission(loader PermissionLoader, required string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := CurrentUserID(c)
		if !ok {
			// Route misconfigured (RequireAuth didn't run first) or no token.
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			return
		}

		perms, err := loader.GetPermissions(userID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "could not load permissions"})
			return
		}

		if slices.Contains(perms, required) {
			c.Next() // allowed
			return
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden: requires permission " + required})
	}
}
