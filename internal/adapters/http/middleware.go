package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"crossxhub_project/services/games-api/internal/application/ports"
	"crossxhub_project/services/games-api/internal/application/usecases"
)

const claimsContextKey = "authClaims"

func AuthMiddleware(authUC *usecases.AuthUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := authUC.VerifyToken(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func getClaims(c *gin.Context) (ports.AuthClaims, bool) {
	raw, ok := c.Get(claimsContextKey)
	if !ok {
		return ports.AuthClaims{}, false
	}
	claims, ok := raw.(ports.AuthClaims)
	if !ok {
		return ports.AuthClaims{}, false
	}
	return claims, true
}
