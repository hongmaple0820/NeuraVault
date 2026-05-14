package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/utils"
)

// Auth JWT 认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", "Missing authorization header"))
			c.Abort()
			return
		}

		// 提取 token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", "Invalid authorization format"))
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 检查token是否在黑名单中
		if utils.TokenBlacklistInstance != nil {
			isBlacklisted, err := utils.TokenBlacklistInstance.IsBlacklisted(c, tokenString)
			if err == nil && isBlacklisted {
				c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", "Token has been revoked"))
				c.Abort()
				return
			}
		}

		// 解析 token
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", "Invalid or expired token"))
			c.Abort()
			return
		}

		// 将用户信息存入 context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user_type", claims.UserType)
		c.Set("creator_level", claims.CreatorLevel)

		c.Next()
	}
}

// RBAC 基于角色的访问控制
func RBAC(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userType, exists := c.Get("user_type")
		if !exists {
			c.JSON(http.StatusForbidden, model.ErrorResponse("FORBIDDEN", "User type not found"))
			c.Abort()
			return
		}

		// 检查角色
		allowed := false
		for _, role := range requiredRoles {
			if userType.(string) == role {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, model.ErrorResponse("FORBIDDEN", "Insufficient permissions"))
			c.Abort()
			return
		}

		c.Next()
	}
}
