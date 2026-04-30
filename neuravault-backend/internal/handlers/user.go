package handlers

import (
	"net/http"

	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/pkg/api"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	db *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{db: db}
}

// GetProfile 获取当前用户信息
func (h *UserHandler) GetProfile(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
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
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var input struct {
		Username string `json:"username,omitempty"`
		Bio      string `json:"bio,omitempty"`
		Avatar   string `json:"avatar_url,omitempty"`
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
	if input.Avatar != "" {
		updates["avatar_url"] = input.Avatar
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"No updates provided",
			nil,
		))
		return
	}

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	if err := h.db.Model(&user).Updates(updates).Error; err != nil {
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
		user,
	))
}

// GetCredits 获取用户积分
func (h *UserHandler) GetCredits(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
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
			"credit_balance":  user.CreditBalance,
			"total_earned":    user.TotalEarned,
			"creator_level":   user.CreatorLevel,
		},
	))
}
