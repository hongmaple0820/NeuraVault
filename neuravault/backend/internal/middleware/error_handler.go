package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			switch err.Type {
			case gin.ErrorTypePublic:
				c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", "An unexpected error occurred"))
			default:
				c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", "An unexpected error occurred"))
			}
		}
	}
}

func SafeErrorResponse(c *gin.Context, status int, code string, publicMsg string) {
	c.JSON(status, model.ErrorResponse(code, publicMsg))
}

func GetSafeErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	safeErrors := map[string]bool{
		"record not found":              true,
		"asset not found":               true,
		"user not found":                true,
		"creator not found":             true,
		"insufficient balance":          true,
		"asset not approved":            true,
		"asset not purchased":           true,
		"invalid credentials":           true,
		"invalid token":                 true,
		"invalid or expired token":      true,
		"Token has been revoked":        true,
		"Missing authorization header":  true,
		"Invalid authorization format":  true,
		"Insufficient permissions":      true,
		"User type not found":           true,
	}

	errMsg := err.Error()
	for safeMsg := range safeErrors {
		if errMsg == safeMsg {
			return errMsg
		}
	}

	return "An unexpected error occurred"
}