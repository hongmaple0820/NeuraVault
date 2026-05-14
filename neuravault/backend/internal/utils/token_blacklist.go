package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TokenBlacklistInstance 全局Token黑名单实例
var TokenBlacklistInstance *TokenBlacklist

// TokenBlacklist Token黑名单管理器
type TokenBlacklist struct {
	client *redis.Client
	prefix string
}

// NewTokenBlacklist 创建Token黑名单管理器
func NewTokenBlacklist(redisURL string) (*TokenBlacklist, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis url: %w", err)
	}

	client := redis.NewClient(opt)
	
	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	tb := &TokenBlacklist{
		client: client,
		prefix: "token:blacklist:",
	}
	
	// 设置全局实例
	TokenBlacklistInstance = tb
	
	return tb, nil
}

// Add 将Token加入黑名单
func (tb *TokenBlacklist) Add(ctx context.Context, token string, expiration time.Duration) error {
	key := tb.prefix + token
	return tb.client.Set(ctx, key, "1", expiration).Err()
}

// IsBlacklisted 检查Token是否在黑名单中
func (tb *TokenBlacklist) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	key := tb.prefix + token
	exists, err := tb.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// Close 关闭连接
func (tb *TokenBlacklist) Close() error {
	return tb.client.Close()
}