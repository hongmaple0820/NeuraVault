package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/service"
)

// handleGetProfile 获取个人信息
func handleGetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	user, err := userService.GetUserByID(userID.(int64))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse("NOT_FOUND", "user not found"))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// handleUpdateProfile 更新个人信息
func handleUpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	var req struct {
		Username string `json:"username"`
		Bio      string `json:"bio"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	
	updates := make(map[string]interface{})
	if req.Username != "" {
		updates["username"] = req.Username
	}
	if req.Bio != "" {
		updates["bio"] = req.Bio
	}
	
	userService.UpdateUser(userID.(int64), updates)
	
	c.JSON(http.StatusOK, model.SuccessResponse("profile updated"))
}

// handleGetUserAssets 获取我的资源
func handleGetUserAssets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	
	var req service.ListAssetsRequest
	req.Page = page
	req.PageSize = pageSize
	req.Status = "approved"
	
	resp, err := assetService.ListAssets(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

// handleListAssets 资源列表
func handleListAssets(c *gin.Context) {
	var req service.ListAssetsRequest
	req.Status = "approved"
	
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	
	resp, err := assetService.ListAssets(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

// handleGetAsset 资源详情
func handleGetAsset(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid asset id"))
		return
	}
	
	assetService.IncrementViewCount(id)
	
	asset, err := assetService.GetAssetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse("NOT_FOUND", "asset not found"))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(asset))
}

// handleSearchAssets 搜索资源
func handleSearchAssets(c *gin.Context) {
	query := c.Query("q")
	assetType := c.Query("asset_type")
	
	var req service.SearchRequest
	req.Search = query
	req.AssetType = assetType
	req.Page = 1
	req.PageSize = 20
	
	resp, err := searchService.SearchAssets(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

// handleGetSuggestions 获取搜索建议
func handleGetSuggestions(c *gin.Context) {
	query := c.Query("q")
	limit := 10
	
	suggestions, err := searchService.GetSearchSuggestions(c.Request.Context(), query, limit)
	if err != nil {
		suggestions = []string{}
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(suggestions))
}

// handleGetHotSearches 获取热门搜索
func handleGetHotSearches(c *gin.Context) {
	limit := 10
	
	hot, err := searchService.GetHotSearches(c.Request.Context(), limit)
	if err != nil {
		hot = []string{}
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(hot))
}

// handleUpdateAsset 更新资源
func handleUpdateAsset(c *gin.Context) {
	assetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid asset id"))
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	updates := make(map[string]interface{})
	if v, ok := body["title"]; ok {
		updates["title"] = v
	}
	if v, ok := body["description"]; ok {
		updates["description"] = v
	}
	if v, ok := body["price_credits"]; ok {
		updates["price_credits"] = v
	}
	if v, ok := body["license_type"]; ok {
		updates["license_type"] = v
	}

	asset, err := assetService.UpdateAsset(assetID, updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(asset))
}

// handleDeleteAsset 删除资源
func handleDeleteAsset(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid asset id"))
		return
	}
	
	assetService.DeleteAsset(id)
	
	c.JSON(http.StatusOK, model.SuccessResponse("deleted"))
}

// handleUploadAsset 上传资源
func handleUploadAsset(c *gin.Context) {
	userID, _ := c.Get("user_id")

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "File is required"))
		return
	}
	defer file.Close()

	var req service.CreateAssetRequest
	req.Title = c.PostForm("title")
	req.Description = c.PostForm("description")
	req.AssetType = c.PostForm("asset_type")
	req.LicenseType = c.PostForm("license_type")
	req.AIModelUsed = c.PostForm("ai_model_used")
	req.PromptUsed = c.PostForm("prompt_used")

	priceStr := c.PostForm("price_credits")
	if priceStr != "" {
		price, err := strconv.Atoi(priceStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid price_credits"))
			return
		}
		req.PriceCredits = price
	}

	categoryStr := c.PostForm("category_id")
	if categoryStr != "" {
		catID, err := strconv.ParseInt(categoryStr, 10, 64)
		if err == nil {
			req.CategoryID = catID
		}
	}

	tagsStr := c.PostForm("tags")
	if tagsStr != "" {
		var tags []string
		if err := json.Unmarshal([]byte(tagsStr), &tags); err == nil {
			req.Tags = tags
		}
	}

	if req.Title == "" || req.AssetType == "" || req.PriceCredits <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "title, asset_type and price_credits are required"))
		return
	}

	asset, err := assetService.CreateAsset(userID.(int64), file, header.Filename, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(asset))
}

// handleDownloadAsset 下载资源
func handleDownloadAsset(c *gin.Context) {
	userID, _ := c.Get("user_id")
	assetID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	
	info, err := tradeService.DownloadAsset(c.Request.Context(), userID.(int64), assetID)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(info))
}

// handleGetPendingAssets 获取待审核列表
func handleGetPendingAssets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := moderationService.GetPendingAssets(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(result))
}

// handleApproveAsset 通过审核
func handleApproveAsset(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	
	err := moderationService.ApproveAsset(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse("approved"))
}

// handleRejectAsset 拒绝审核
func handleRejectAsset(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	
	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	
	err := moderationService.RejectAsset(id, req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse("rejected"))
}

// handleGetNotifications 获取通知列表
func handleGetNotifications(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	notifications, err := notificationService.GetUserNotifications(c.Request.Context(), userID.(int64), 1, 20)
	if err != nil {
		c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
			"items": []interface{}{},
			"total":   0,
			"page":    1,
			"page_size": 20,
		}))
		return
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"items": notifications,
		"total":   0,
		"page":    1,
		"page_size": 20,
	}))
}

// handleMarkAsRead 标记为已读
func handleMarkAsRead(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	
	notificationService.MarkAsRead(c.Request.Context(), id, userID.(int64))
	
	c.JSON(http.StatusOK, model.SuccessResponse("ok"))
}

// handleMarkAllAsRead 全部已读
func handleMarkAllAsRead(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	notificationService.MarkAllAsRead(c.Request.Context(), userID.(int64))
	
	c.JSON(http.StatusOK, model.SuccessResponse("ok"))
}

// handleGetUnreadCount 获取未读数量
func handleGetUnreadCount(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	count := 0
	nc, err := notificationService.GetUnreadCount(c.Request.Context(), userID.(int64))
	if err == nil {
		count = int(nc)
	}
	
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"unread_count": count,
	}))
}

// handleCreateWithdrawal 创建提现申请
func handleCreateWithdrawal(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		Amount        int64  `json:"amount" binding:"required"`
		Method        string `json:"method" binding:"required"`
		AlipayAccount string `json:"alipay_account"`
		BankName      string `json:"bank_name"`
		BankAccount   string `json:"bank_account"`
		AccountName   string `json:"account_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	user, err := userService.GetUserByID(userID.(int64))
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse("NOT_FOUND", "user not found"))
		return
	}

	if user.CreditBalance < int(req.Amount) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "insufficient balance"))
		return
	}

	if req.Amount < 1000 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "minimum withdrawal is 1000 credits"))
		return
	}

	withdrawal := model.WithdrawalRequest{
		UserID:        userID.(int64),
		Amount:        req.Amount,
		CreditAmount:  float64(req.Amount) / 100.0,
		Method:        req.Method,
		Status:        "pending",
	}

	if req.Method == "alipay" {
		withdrawal.AlipayAccount = req.AlipayAccount
	} else if req.Method == "bank" {
		withdrawal.BankName = req.BankName
		withdrawal.BankAccount = req.BankAccount
		withdrawal.AccountName = req.AccountName
	}

	if err := localDB.Create(&withdrawal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	if err := userService.DeductCredits(userID.(int64), int(req.Amount)); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(withdrawal))
}

// handleLikeAsset 点赞资源
func handleLikeAsset(c *gin.Context) {
	assetID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse("BAD_REQUEST", "Invalid asset id"))
		return
	}

	assetService.IncrementViewCount(assetID)

	c.JSON(http.StatusOK, model.SuccessResponse("liked"))
}
	
