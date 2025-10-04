package middleware

import (
	"net/http"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/utils"
	"github.com/gin-gonic/gin"
)

func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				utils.ErrorResponse(ctx, http.StatusInternalServerError, "Internal server error")
			}
		}()

		ctx.Next()

		if len(ctx.Errors) > 0 {
			err := ctx.Errors.Last()
			switch err.Type {
			case gin.ErrorTypeBind:
				utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body")
			case gin.ErrorTypePublic:
				utils.ErrorResponse(ctx, http.StatusInternalServerError, err.Error())
			default:
				utils.ErrorResponse(ctx, http.StatusInternalServerError, "Unknown error")
			}
		}
	}
}
