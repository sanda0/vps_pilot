package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/utils"
)

// UserFinder looks up the user a session token belongs to.
type UserFinder interface {
	FindUserById(ctx context.Context, id int64) (db.User, error)
}

// JwtAuthMiddleware accepts a request with a valid session token whose user
// still exists and whose password hasn't been reset since the token was issued,
// and sets user_id and user_role. The user is read on every
// request so a removed user or a changed role takes effect immediately rather
// than when the token expires.
func JwtAuthMiddleware(users UserFinder) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := utils.TokenValid(c); err != nil {
			c.String(http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}
		id, sessionVersion, err := utils.ExtractTokenID(c)
		if err != nil {
			c.String(http.StatusUnauthorized, err.Error())
			c.Abort()
			return
		}
		user, err := users.FindUserById(c.Request.Context(), int64(id))
		if err != nil || user.SessionVersion != sessionVersion {
			c.String(http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}
		c.Set("user_id", id)
		c.Set("user_role", roles.Role(user.Role))

		c.Next()
	}
}

// RequireRole lets the request through only if the signed-in user's role
// allows what min requires. It must run after JwtAuthMiddleware.
func RequireRole(min roles.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("user_role")
		r, _ := role.(roles.Role)
		if !r.Allows(min) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "your role does not allow this"})
			return
		}
		c.Next()
	}
}
