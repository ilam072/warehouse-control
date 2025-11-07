package middlewares

import (
	"github.com/ilam072/warehouse-control/pkg/jwt"
	"github.com/wb-go/wbf/ginext"
	"net/http"
	"strings"
	"time"
)

const bearerPrefix = "Bearer "

func Auth(manager *jwt.Manager) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, bearerPrefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "unauthorized"})
			return
		}

		token := strings.TrimPrefix(authHeader, bearerPrefix)

		claims, err := manager.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "unauthorized"})
			return
		}

		if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ginext.H{"error": "token expired"})
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// RequireRoles — middleware для проверки ролей
// Пример использования:
//
//	r.GET("/items", Auth(jwtManager), RequireRoles("admin", "manager"), handler)
func RequireRoles(allowed ...string) ginext.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, role := range allowed {
		allowedSet[role] = struct{}{}
	}

	return func(c *ginext.Context) {
		role, ok := c.Get("role")
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": "no role in context"})
			return
		}

		if _, ok := allowedSet[role.(string)]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, ginext.H{"error": "forbidden"})
			return
		}

		c.Next()
	}
}
