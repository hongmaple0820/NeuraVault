package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/neuravault/backend/internal/model"
	"github.com/neuravault/backend/internal/service"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter() (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)
	
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect test database")
	}
	
	db.AutoMigrate(
		&model.User{},
		&model.Transaction{},
		&model.Download{},
		&model.PaymentPackage{},
		&model.PaymentTransaction{},
		&model.Review{},
		&model.Notification{},
		&model.Category{},
	)
	
	userService = service.NewUserService(db)
	tradeService = service.NewTradeService(db)
	notificationService = service.NewNotificationService(db)
	paymentService = service.NewPaymentService(db)
	
	r := gin.New()
	
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handleRegister)
			auth.POST("/login", handleLogin)
			auth.POST("/logout", handleLogout)
		}
		
		payments := v1.Group("/payments")
		{
			payments.GET("/packages", handleGetPaymentPackages)
		}
	}
	
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	
	return r, db
}

func TestHealthCheck(t *testing.T) {
	router, _ := setupTestRouter()
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "ok", response["status"])
}

func TestHandleRegister(t *testing.T) {
	router, _ := setupTestRouter()
	
	t.Run("成功注册", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"username": "testuser",
			"email":    "test@example.com",
			"password": "password123",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, "OK", response["code"])
		
		data := response["data"].(map[string]interface{})
		assert.NotEmpty(t, data["token"])
		assert.NotEmpty(t, data["refresh_token"])
	})
	
	t.Run("缺少必填字段", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"username": "testuser",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	
	t.Run("邮箱格式无效", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"username": "baduser",
			"email":    "invalid-email",
			"password": "password123",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	
	t.Run("密码太短", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"username": "shortuser",
			"email":    "short@example.com",
			"password": "123",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestHandleRegisterAndLogin(t *testing.T) {
	router, db := setupTestRouter()
	
	// 使用 service 层直接创建用户（绕过 phone 唯一约束问题）
	svc := service.NewUserService(db)
	user, err := svc.CreateUser("loginuser", "login@example.com", "password123")
	assert.NoError(t, err)
	assert.NotNil(t, user)
	
	t.Run("成功登录", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"email":    "login@example.com",
			"password": "password123",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, "OK", response["code"])
		
		data := response["data"].(map[string]interface{})
		assert.NotEmpty(t, data["token"])
	})
	
	t.Run("密码错误", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"email":    "login@example.com",
			"password": "wrongpassword",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
	
	t.Run("用户不存在", func(t *testing.T) {
		body, _ := json.Marshal(map[string]string{
			"email":    "nonexistent@example.com",
			"password": "password123",
		})
		
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
		
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, "UNAUTHORIZED", response["code"])
	})
}

func TestHandleLogout(t *testing.T) {
	router, _ := setupTestRouter()
	
	t.Run("成功登出", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/logout", nil)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, "OK", response["code"])
	})
}

func TestHandleGetPaymentPackages(t *testing.T) {
	router, _ := setupTestRouter()
	
	t.Run("获取套餐列表", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/payments/packages", nil)
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestRegisterDuplicateEmail(t *testing.T) {
	router, _ := setupTestRouter()
	
	// 第一次注册
	body1, _ := json.Marshal(map[string]string{
		"username": "user1",
		"email":    "dup@example.com",
		"password": "password123",
	})
	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body1))
	req1.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)
	
	// 重复邮箱注册
	body2, _ := json.Marshal(map[string]string{
		"username": "user2",
		"email":    "dup@example.com",
		"password": "password456",
	})
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusBadRequest, w2.Code)
	
	var response map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &response)
	assert.Equal(t, "BAD_REQUEST", response["code"])
}
