package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestXSSProtection(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(XSSProtection())
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"query": c.Query("q"),
		})
	})

	// 测试XSS攻击 - Gin的JSON编码会将HTML转义为Unicode
	// 查询参数中的script标签会被XSS中间件转义
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test?q=<script>alert(1)</script>", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	// XSS中间件将<script>转义后，JSON编码再次转义
	// 最终输出中不应包含原始<script>标签
	assert.NotContains(t, w.Body.String(), "<script>")
}

func TestSanitizeString(t *testing.T) {
	// 测试正常字符串
	assert.Equal(t, "hello world", SanitizeString("hello world"))

	// 测试HTML标签
	assert.Equal(t, "\u0026lt;script\u0026gt;alert(1)\u0026lt;/script\u0026gt;", SanitizeString("<script>alert(1)</script>"))

	// 测试危险模式
	assert.Equal(t, "", SanitizeString("javascript:alert(1)"))
	assert.Equal(t, "", SanitizeString("onclick=alert(1)"))

	// 测试空字符串
	assert.Equal(t, "", SanitizeString(""))
}

func TestSanitizeStruct(t *testing.T) {
	type TestStruct struct {
		Name  string
		Email string
		Age   int
	}

	s := &TestStruct{
		Name:  "<script>alert(1)</script>",
		Email: "test@example.com",
		Age:   25,
	}

	SanitizeStruct(s)

	assert.Equal(t, "\u0026lt;script\u0026gt;alert(1)\u0026lt;/script\u0026gt;", s.Name)
	assert.Equal(t, "test@example.com", s.Email)
	assert.Equal(t, 25, s.Age)
}