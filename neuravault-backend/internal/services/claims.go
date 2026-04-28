package services

import "github.com/golang-jwt/jwt/v5"

// Claims JWT Claims
type Claims struct {
	UserID       int64  `json:"user_id"`
	Username     string `json:"username"`
	UserType     string `json:"user_type"`
	CreatorLevel int    `json:"creator_level"`
	jwt.RegisteredClaims
}
