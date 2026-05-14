package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestInitJWTSecret(t *testing.T) {
	// 测试正常初始化
	assert.NotPanics(t, func() {
		InitJWTSecret("test-secret-key-12345")
	})

	// 测试空密钥
	assert.Panics(t, func() {
		InitJWTSecret("")
	})

	// 测试默认密钥
	assert.Panics(t, func() {
		InitJWTSecret("neuravault-secret-key-change-in-production")
	})
}

func TestGenerateToken(t *testing.T) {
	InitJWTSecret("test-secret-key-12345")

	token, err := GenerateToken(1, "testuser", "user", 1)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestParseToken(t *testing.T) {
	InitJWTSecret("test-secret-key-12345")

	// 生成token
	token, err := GenerateToken(1, "testuser", "user", 1)
	assert.NoError(t, err)

	// 解析token
	claims, err := ParseToken(token)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), claims.UserID)
	assert.Equal(t, "testuser", claims.Username)
	assert.Equal(t, "user", claims.UserType)
	assert.Equal(t, 1, claims.CreatorLevel)
}

func TestParseToken_Invalid(t *testing.T) {
	InitJWTSecret("test-secret-key-12345")

	// 测试无效token
	_, err := ParseToken("invalid-token")
	assert.Error(t, err)
}

func TestGenerateRefreshToken(t *testing.T) {
	InitJWTSecret("test-secret-key-12345")

	token, err := GenerateRefreshToken(1)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestParseRefreshToken(t *testing.T) {
	InitJWTSecret("test-secret-key-12345")

	// 生成刷新token
	token, err := GenerateRefreshToken(1)
	assert.NoError(t, err)

	// 解析刷新token
	userID, err := ParseRefreshToken(token)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), userID)
}

func TestTokenExpiration(t *testing.T) {
	InitJWTSecret("test-secret-key-12345")

	// 生成短期token
	claims := Claims{
		UserID:   1,
		Username: "testuser",
		UserType: "user",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Second)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(jwtSecret)

	// 解析应该失败
	_, err := ParseToken(tokenString)
	assert.Error(t, err)
}