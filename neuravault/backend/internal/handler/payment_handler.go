package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/service"
)

// handleGetPaymentPackages 获取积分套餐
func handleGetPaymentPackages(c *gin.Context) {
	packages, err := paymentService.GetPaymentPackages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    "OK",
		"message": "success",
		"data":    packages,
	})
}

// handleCreatePaymentOrder 创建支付订单
func handleCreatePaymentOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req service.CreateOrderReq
	req.UserID = userID.(int64)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.SuccessURL == "" || req.CancelURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "success_url and cancel_url required"})
		return
	}

	order, err := paymentService.CreateOrder(c, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    "OK",
		"message": "success",
		"data":    order,
	})
}

// handleVerifyPayment 验证支付结果
func handleVerifyPayment(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id required"})
		return
	}

	transaction, err := paymentService.VerifyStripePayment(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    "OK",
		"message": "success",
		"data":    transaction,
	})
}

// handleGetPaymentHistory 获取支付历史
func handleGetPaymentHistory(c *gin.Context) {
	userID, _ := c.Get("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var total int64
	localDB.Model(&model.Transaction{}).Where("user_id = ?", userID).Count(&total)

	var transactions []model.Transaction
	offset := (page - 1) * pageSize
	localDB.Where("user_id = ?", userID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&transactions)

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"transactions": transactions,
		"total":        total,
		"page":         page,
		"page_size":    pageSize,
	}))
}
