package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/neuravault/backend/internal/middleware"
	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/internal/services"
	"github.com/neuravault/backend/pkg/api"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(db *gorm.DB, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		authService: services.NewAuthService(db, jwtSecret),
	}
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var input services.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	user, err := h.authService.Register(&input)
	if err != nil {
		status := http.StatusInternalServerError
		code := "INTERNAL_ERROR"

		if err == services.ErrEmailExists || err == services.ErrUsernameExists {
			status = http.StatusConflict
			code = "CONFLICT"
		}

		c.JSON(status, api.NewErrorResponse(code, err.Error(), nil))
		return
	}

	c.JSON(http.StatusCreated, api.NewSuccessResponse(
		"USER_CREATED",
		"User registered successfully",
		gin.H{"user": user},
	))
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var input services.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	user, tokens, err := h.authService.Login(&input)
	if err != nil {
		status := http.StatusUnauthorized
		code := "UNAUTHORIZED"

		if err == services.ErrUserNotFound {
			status = http.StatusNotFound
		} else if err == services.ErrUserBanned {
			code = "USER_BANNED"
		}

		c.JSON(status, api.NewErrorResponse(code, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"LOGIN_SUCCESS",
		"Login successful",
		gin.H{
			"user":  user,
			"tokens": tokens,
		},
	))
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	// TODO: 将 Token 加入黑名单
	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"LOGOUT_SUCCESS",
		"Logout successful",
		nil,
	))
}

// RefreshToken 刷新 Token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	tokens, err := h.authService.RefreshToken(input.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
			"UNAUTHORIZED",
			"Invalid refresh token",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"TOKEN_REFRESHED",
		"Token refreshed successfully",
		tokens,
	))
}

// GetProfile 获取当前用户信息
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, api.NewErrorResponse(
			"UNAUTHORIZED",
			"User not found",
			nil,
		))
		return
	}

	user, err := h.authService.GetUserByID(userID.(int64))
	if err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Profile retrieved successfully",
		user,
	))
}

// UpdateProfile 更新用户信息
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id").(int64)

	var input struct {
		Username string `json:"username,omitempty"`
		Bio      string `json:"bio,omitempty"`
		AvatarURL string `json:"avatar_url,omitempty"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	updates := make(map[string]interface{})
	if input.Username != "" {
		updates["username"] = input.Username
	}
	if input.Bio != "" {
		updates["bio"] = input.Bio
	}
	if input.AvatarURL != "" {
		updates["avatar_url"] = input.AvatarURL
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"No updates provided",
			nil,
		))
		return
	}

	if err := services.GetDB().Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to update profile",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Profile updated successfully",
		nil,
	))
}

// GetCredits 获取积分余额
func (h *AuthHandler) GetCredits(c *gin.Context) {
	userID, _ := c.Get("user_id").(int64)

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"Credits retrieved successfully",
		gin.H{
			"credit_balance": user.CreditBalance,
			"total_earned":   user.TotalEarned,
		},
	))
}
