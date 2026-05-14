package middleware

import (
	"html"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// XSSProtection XSS防护中间件
func XSSProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 对查询参数进行HTML转义
		for key, values := range c.Request.URL.Query() {
			escapedValues := make([]string, len(values))
			for i, value := range values {
				escapedValues[i] = html.EscapeString(value)
			}
			c.Request.URL.Query()[key] = escapedValues
		}

		// 对表单数据进行HTML转义
		if c.Request.Form != nil {
			for key, values := range c.Request.Form {
				escapedValues := make([]string, len(values))
				for i, value := range values {
					escapedValues[i] = html.EscapeString(value)
				}
				c.Request.Form[key] = escapedValues
			}
		}

		c.Next()
	}
}

// SanitizeString 对字符串进行XSS清理
func SanitizeString(input string) string {
	// HTML转义
	sanitized := html.EscapeString(input)
	
	// 移除潜在的危险标签和属性
	dangerousPatterns := []string{
		"javascript:",
		"data:",
		"vbscript:",
		"onload=",
		"onerror=",
		"onclick=",
		"onmouseover=",
		"<script",
		"</script",
	}
	
	lower := strings.ToLower(sanitized)
	for _, pattern := range dangerousPatterns {
		if strings.Contains(lower, pattern) {
			// 如果包含危险模式，返回空字符串
			return ""
		}
	}
	
	return sanitized
}

// SanitizeStruct 对结构体中的字符串字段进行XSS清理
func SanitizeStruct(v interface{}) {
	val := reflect.ValueOf(v).Elem()
	
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		if field.Kind() == reflect.String && field.CanSet() {
			field.SetString(SanitizeString(field.String()))
		}
	}
}