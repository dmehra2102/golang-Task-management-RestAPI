package middleware

import (
	"net/http"
	"strings"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/utils"
	"github.com/dmehra2102/golang-Task-management-RestAPI/pkg/auth"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "Authorization header required")
			ctx.Abort()
			return
		}

		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid authoriation header")
			ctx.Abort()
			return
		}

		userID, err := auth.ValidateJWT(bearerToken[1])
		if err != nil {
			utils.ErrorResponse(ctx, http.StatusUnauthorized, "Invalid or expired token")
			ctx.Abort()
			return
		}

		// Setting userID in context
		ctx.Set("userID", userID)
		ctx.Next()
	}
}
