package middleware

import (
	"net/http"
	"strings"

	"github.com/neuravault/backend/pkg/api"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Claims JWT 声明
type Claims struct {
	UserID        int64  `json:"user_id"`
	Username      string `json:"username"`
	UserType      string `json:"user_type"`
	CreatorLevel int    `json:"creator_level"`
	jwt.RegisteredClaims
}

type JWTConfig struct {
	SecretKey string
}

var jwtConfig JWTConfig

// InitJWT 初始化 JWT 配置
func InitJWT(secretKey string) {
	jwtConfig.SecretKey = secretKey
}

// Auth JWT 认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
				"UNAUTHORIZED",
				"Missing authorization header",
				nil,
			))
			c.Abort()
			return
		}

		// 提取 Token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
				"UNAUTHORIZED",
				"Invalid authorization format",
				nil,
			))
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 解析 Token
		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtConfig.SecretKey), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
				"UNAUTHORIZED",
				"Invalid token",
				err.Error(),
			))
			c.Abort()
			return
		}

		// 提取 Claims
		claims, ok := token.Claims.(*Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
				"UNAUTHORIZED",
				"Invalid token claims",
				nil,
			))
			c.Abort()
			return
		}

		// 设置用户信息到 Context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user_type", claims.UserType)
		c.Set("creator_level", claims.CreatorLevel)

		c.Next()
	}
}

// CreatorRequired 创作者权限检查
func CreatorRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userType, exists := c.Get("user_type")
		if !exists {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
				"UNAUTHORIZED",
				"User not authenticated",
				nil,
			))
			c.Abort()
			return
		}

		// 检查是否为创作者或管理员
		if userType != "creator" && userType != "admin" {
			c.JSON(http.StatusForbidden, api.NewErrorResponse(
				"FORBIDDEN",
				"Creator role required",
				nil,
			))
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminRequired 管理员权限检查
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userType, exists := c.Get("user_type")
		if !exists {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
				"UNAUTHORIZED",
				"User not authenticated",
				nil,
			))
			c.Abort()
			return
		}

		if userType != "admin" {
			c.JSON(http.StatusForbidden, api.NewErrorResponse(
				"FORBIDDEN",
				"Admin role required",
				nil,
			))
			c.Abort()
			return
		}

		c.Next()
	}
}
