package services

import (
	"errors"
	"time"

	"github.com/neuravault/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidPassword  = errors.New("invalid password")
	ErrUserBanned       = errors.New("user account is banned")
	ErrEmailExists      = errors.New("email already exists")
	ErrUsernameExists   = errors.New("username already exists")
)

type AuthService struct {
	db         *gorm.DB
	jwtSecret  []byte
}

type RegisterInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone,omitempty"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

func NewAuthService(db *gorm.DB, jwtSecret string) *AuthService {
	return &AuthService{
		db:        db,
		jwtSecret: []byte(jwtSecret),
	}
}

// Register 用户注册
func (s *AuthService) Register(input *RegisterInput) (*models.User, error) {
	// 检查邮箱是否存在
	var existingUser models.User
	if err := s.db.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		return nil, ErrEmailExists
	}

	// 检查用户名是否存在
	if err := s.db.Where("username = ?", input.Username).First(&existingUser).Error; err == nil {
		return nil, ErrUsernameExists
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &models.User{
		Username:          input.Username,
		Email:             input.Email,
		Phone:             input.Phone,
		PasswordHash:      string(hashedPassword),
		UserType:          "user",
		CreatorLevel:      1,
		CreditBalance:     100, // 注册赠送 100 积分
		VerificationStatus: "unverified",
		Status:            "active",
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(input *LoginInput) (*models.User, *TokenResponse, error) {
	// 查找用户
	var user models.User
	if err := s.db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrUserNotFound
		}
		return nil, nil, err
	}

	// 检查用户状态
	if user.Status == "banned" {
		return nil, nil, ErrUserBanned
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, nil, ErrInvalidPassword
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	s.db.Save(&user)

	// 生成 Token
	tokenResponse, err := s.GenerateToken(&user)
	if err != nil {
		return nil, nil, err
	}

	return &user, tokenResponse, nil
}

// GenerateToken 生成 JWT Token
func (s *AuthService) GenerateToken(user *models.User) (*TokenResponse, error) {
	// 生成 Access Token (15 分钟)
	accessTokenClaims := s.createClaims(user, 15*time.Minute)
	accessToken, err := s.createToken(accessTokenClaims)
	if err != nil {
		return nil, err
	}

	// 生成 Refresh Token (7 天)
	refreshTokenClaims := s.createClaims(user, 7*24*time.Hour)
	refreshToken, err := s.createToken(refreshTokenClaims)
	if err != nil {
		return nil, err
	}

	// 保存 Refresh Token 到数据库
	dbToken := &models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}
	s.db.Create(dbToken)

	return &TokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes
		RefreshToken: refreshToken,
	}, nil
}

// createClaims 创建 JWT Claims
func (s *AuthService) createClaims(user *models.User, duration time.Duration) *Claims {
	return &Claims{
		UserID:           user.ID,
		Username:         user.Username,
		UserType:         user.UserType,
		CreatorLevel:     user.CreatorLevel,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   string(rune(user.ID)),
		},
	}
}

// createToken 创建 JWT Token
func (s *AuthService) createToken(claims *Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// RefreshToken 刷新 Token
func (s *AuthService) RefreshToken(refreshToken string) (*TokenResponse, error) {
	// 验证 Token
	token, err := jwt.ParseWithClaims(refreshToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	// 提取 Claims
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	// 查找用户
	var user models.User
	if err := s.db.First(&user, claims.UserID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	// 生成新 Token
	return s.GenerateToken(&user)
}

// GetUserByID 根据 ID 获取用户
func (s *AuthService) GetUserByID(userID int64) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}
