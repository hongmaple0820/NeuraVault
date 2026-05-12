package service

import (
	"errors"
	"time"

	"github.com/neuravault/backend/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(username, email, password string) (*model.User, error) {
	// 检查邮箱是否已存在
	var existingUser model.User
	if err := s.db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errors.New("email already exists")
	}

	// 检查用户名是否已存在
	if err := s.db.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("username already exists")
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username:           username,
		Email:              email,
		PasswordHash:       string(hashedPassword),
		UserType:           "user",
		CreatorLevel:       1,
		CreditBalance:      100, // 注册赠送 100 积分
		VerificationStatus: "unverified",
		Status:             "active",
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByID 根据 ID 获取用户
func (s *UserService) GetUserByID(id int64) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// VerifyPassword 验证密码
func (s *UserService) VerifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id int64, updates map[string]interface{}) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if err := s.db.Model(&user).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateLastLogin 更新最后登录时间
func (s *UserService) UpdateLastLogin(id int64) error {
	now := time.Now()
	return s.db.Model(&model.User{}).Where("id = ?", id).Update("last_login_at", now).Error
}

// AddCredits 增加积分
func (s *UserService) AddCredits(id int64, amount int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, id).Error; err != nil {
			return err
		}

		return tx.Model(&user).Update("credit_balance", user.CreditBalance+amount).Error
	})
}

// DeductCredits 扣除积分
func (s *UserService) DeductCredits(id int64, amount int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&user, id).Error; err != nil {
			return err
		}

		if user.CreditBalance < amount {
			return errors.New("insufficient balance")
		}

		return tx.Model(&user).Update("credit_balance", user.CreditBalance-amount).Error
	})
}

// UpdateCreatorLevel 更新创作者等级
func (s *UserService) UpdateCreatorLevel(id int64, level int) error {
	return s.db.Model(&model.User{}).Where("id = ?", id).Update("creator_level", level).Error
}
