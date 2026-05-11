package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/utils"
)

// handleRegister 用户注册
func handleRegister(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=50"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	user, err := userService.CreateUser(req.Username, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username, user.UserType, user.CreatorLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"user":          user,
	}))
}

// handleLogin 用户登录
func handleLogin(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	user, err := userService.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", "invalid credentials"))
		return
	}

	if !userService.VerifyPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", "invalid credentials"))
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username, user.UserType, user.CreatorLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	userService.UpdateLastLogin(user.ID)

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"user":          user,
	}))
}

// handleLogout 用户登出
func handleLogout(c *gin.Context) {
	c.JSON(http.StatusOK, model.SuccessResponse("logged out"))
}

// handleRefreshToken 刷新 Token
func handleRefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	userID, err := utils.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse("UNAUTHORIZED", err.Error()))
		return
	}

	newToken, err := utils.GenerateToken(userID, "", "user", 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"token": newToken,
	}))
}
