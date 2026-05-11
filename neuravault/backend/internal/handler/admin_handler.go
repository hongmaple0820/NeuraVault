package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
)

// handleGetDashboard 获取仪表盘数据
func handleGetDashboard(c *gin.Context) {
	var userCount int64
	var assetCount int64
	var downloadCount int64
	var revenue float64

	localDB.Model(&model.User{}).Count(&userCount)
	localDB.Model(&model.Asset{}).Count(&assetCount)
	localDB.Model(&model.Download{}).Count(&downloadCount)

	var result struct {
		Total float64
	}
	localDB.Model(&model.Transaction{}).Where("type = ? AND status = ?", "earn", "completed").Select("COALESCE(SUM(amount), 0) as total").Scan(&result)
	revenue = result.Total

	var pendingCount int64
	localDB.Model(&model.Asset{}).Where("status = ?", "pending").Count(&pendingCount)

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"users":           userCount,
		"assets":          assetCount,
		"pending_reviews": pendingCount,
		"downloads":       downloadCount,
		"revenue":         revenue,
	}))
}

// handleGetUsers 获取用户列表
func handleGetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.DefaultQuery("search", "")

	query := localDB.Model(&model.User{})

	if search != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	var total int64
	query.Count(&total)

	var users []model.User
	offset := (page - 1) * pageSize
	query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users)

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"list":      users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}))
}

// handleUpdateUser 更新用户
func handleUpdateUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid user id"))
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	updates := make(map[string]interface{})
	if v, ok := body["status"]; ok {
		updates["status"] = v
	}
	if v, ok := body["user_type"]; ok {
		updates["user_type"] = v
	}
	if v, ok := body["verification_status"]; ok {
		updates["verification_status"] = v
	}

	if len(updates) > 0 {
		localDB.Model(&model.User{}).Where("id = ?", userID).Updates(updates)
	}

	c.JSON(http.StatusOK, model.SuccessResponse("updated"))
}

// handleAdjustCredits 调整积分
func handleAdjustCredits(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid user id"))
		return
	}

	var req struct {
		Amount int    `json:"amount" binding:"required"`
		Action string `json:"action" binding:"required"`
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	if req.Action == "add" {
		if err := userService.AddCredits(userID, req.Amount); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
			return
		}
	} else if req.Action == "deduct" {
		if err := userService.DeductCredits(userID, req.Amount); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
			return
		}
	} else {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "action must be add or deduct"))
		return
	}

	transaction := model.Transaction{
		UserID:      userID,
		Type:        req.Action,
		Amount:      req.Amount,
		Description: req.Reason,
		Status:      "completed",
	}
	localDB.Create(&transaction)

	c.JSON(http.StatusOK, model.SuccessResponse("adjusted"))
}
