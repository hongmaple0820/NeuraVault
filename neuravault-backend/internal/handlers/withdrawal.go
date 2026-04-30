package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/models"
	"github.com/neuravault/backend/pkg/api"
	"gorm.io/gorm"
)

type WithdrawalHandler struct {
	db *gorm.DB
}

func NewWithdrawalHandler(db *gorm.DB) *WithdrawalHandler {
	return &WithdrawalHandler{db: db}
}

// CreateWithdrawal 申请提现
func (h *WithdrawalHandler) CreateWithdrawal(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var input struct {
		Amount        float64 `json:"amount" binding:"required,min=10"`
		PaymentMethod string  `json:"payment_method" binding:"required,oneof=alipay wechat bank_transfer stripe"`
		AccountInfo   string  `json:"account_info" binding:"required"` // JSON 字符串
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	// 验证 account_info 是有效的 JSON
	var accountData map[string]interface{}
	if err := json.Unmarshal([]byte(input.AccountInfo), &accountData); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INVALID_ACCOUNT",
			"Account info must be valid JSON",
			err.Error(),
		))
		return
	}

	// 查询用户信息
	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	// 检查可提现金额
	if user.TotalEarned < input.Amount {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INSUFFICIENT_EARNINGS",
			"可提现金额不足",
			gin.H{
				"required":     input.Amount,
				"total_earned": user.TotalEarned,
				"available":    user.TotalEarned,
			},
		))
		return
	}

	// 计算手续费（10%）
	fee := input.Amount * 0.1
	actualAmount := input.Amount - fee

	// 开启事务
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 创建提现记录
	withdrawal := models.Withdrawal{
		UserID:        userID,
		Amount:        input.Amount,
		Fee:           fee,
		ActualAmount:  actualAmount,
		PaymentMethod: input.PaymentMethod,
		AccountInfo:   input.AccountInfo,
		Status:        "pending",
	}

	if err := tx.Create(&withdrawal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to create withdrawal",
			err.Error(),
		))
		return
	}

	// 记录交易流水
	transaction := models.Transaction{
		UserID:        userID,
		Type:          "withdraw",
		Amount:        int(input.Amount),
		BalanceBefore: int(user.TotalEarned),
		BalanceAfter:  int(user.TotalEarned - input.Amount),
		Description:   "提现申请：" + withdrawal.TransactionID,
		Status:        "pending",
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to record transaction",
			err.Error(),
		))
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to commit transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, api.NewSuccessResponse(
		"WITHDRAWAL_CREATED",
		"提现申请已提交，等待审核",
		withdrawal,
	))
}

// GetWithdrawals 获取提现记录
func (h *WithdrawalHandler) GetWithdrawals(c *gin.Context) {
	userIDRaw, _ := c.Get("user_id")
	userID := userIDRaw.(int64)

	var withdrawals []models.Withdrawal
	h.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&withdrawals)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"提现记录获取成功",
		gin.H{
			"withdrawals": withdrawals,
			"total":       len(withdrawals),
		},
	))
}

// AdminListWithdrawals 管理员获取所有提现申请
func (h *WithdrawalHandler) AdminListWithdrawals(c *gin.Context) {
	status := c.DefaultQuery("status", "pending")
	page := 1
	pageSize := 20

	var withdrawals []models.Withdrawal
	query := h.db.Preload("User")

	if status != "all" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Model(&models.Withdrawal{}).Count(&total)

	query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&withdrawals)

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"提现申请列表获取成功",
		gin.H{
			"withdrawals": withdrawals,
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
		},
	))
}

// AdminApproveWithdrawal 管理员审核通过提现
func (h *WithdrawalHandler) AdminApproveWithdrawal(c *gin.Context) {
	adminIDRaw, _ := c.Get("user_id")
	adminID := adminIDRaw.(int64)
	id := c.Param("id")

	// 开启事务
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 查询提现记录
	var withdrawal models.Withdrawal
	if err := tx.First(&withdrawal, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"提现申请不存在",
			err.Error(),
		))
		return
	}

	if withdrawal.Status != "pending" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INVALID_STATUS",
			"只有待审核的提现申请可以审批",
			gin.H{
				"current_status": withdrawal.Status,
			},
		))
		return
	}

	// 更新状态
	now := time.Now()
	withdrawal.Status = "approved"
	withdrawal.ProcessedBy = &adminID
	withdrawal.ProcessedAt = &now

	if err := tx.Save(&withdrawal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to update withdrawal",
			err.Error(),
		))
		return
	}

	// 更新交易记录状态
	h.db.Model(&models.Transaction{}).
		Where("description LIKE ?", "提现申请：%"+withdrawal.TransactionID+"%").
		Update("status", "completed")

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to commit transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"提现申请已批准",
		withdrawal,
	))
}

// AdminRejectWithdrawal 管理员拒绝提现
func (h *WithdrawalHandler) AdminRejectWithdrawal(c *gin.Context) {
	adminIDRaw, _ := c.Get("user_id")
	adminID := adminIDRaw.(int64)
	id := c.Param("id")

	var input struct {
		Reason string `json:"reason" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"BAD_REQUEST",
			"Invalid input",
			err.Error(),
		))
		return
	}

	// 开启事务
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 查询提现记录
	var withdrawal models.Withdrawal
	if err := tx.First(&withdrawal, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, api.NewErrorResponse(
			"NOT_FOUND",
			"提现申请不存在",
			err.Error(),
		))
		return
	}

	if withdrawal.Status != "pending" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(
			"INVALID_STATUS",
			"只有待审核的提现申请可以拒绝",
			gin.H{
				"current_status": withdrawal.Status,
			},
		))
		return
	}

	// 更新状态
	now := time.Now()
	withdrawal.Status = "rejected"
	withdrawal.ProcessedBy = &adminID
	withdrawal.ProcessedAt = &now
	withdrawal.RejectReason = input.Reason

	if err := tx.Save(&withdrawal).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to update withdrawal",
			err.Error(),
		))
		return
	}

	// 更新交易记录状态
	h.db.Model(&models.Transaction{}).
		Where("description LIKE ?", "提现申请：%"+withdrawal.TransactionID+"%").
		Update("status", "rejected")

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(
			"INTERNAL_ERROR",
			"Failed to commit transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, api.NewSuccessResponse(
		"OK",
		"提现申请已拒绝",
		withdrawal,
	))
}
