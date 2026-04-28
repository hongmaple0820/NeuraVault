package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	Storage  StorageConfig  `yaml:"storage"`
	JWT      JWTConfig      `yaml:"jwt"`
	Upload   UploadConfig   `yaml:"upload"`
	Creator  CreatorConfig  `yaml:"creator"`
	Review   ReviewConfig   `yaml:"review"`
	Withdrawal WithdrawalConfig `yaml:"withdrawal"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	URL string `yaml:"url"`
}

type RedisConfig struct {
	URL string `yaml:"url"`
}

type StorageConfig struct {
	Type   string       `yaml:"type"`
	Local  LocalConfig  `yaml:"local"`
	Minio  MinioConfig  `yaml:"minio"`
}

type LocalConfig struct {
	BaseDir string `yaml:"base_dir"`
	BaseURL string `yaml:"base_url"`
}

type MinioConfig struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Bucket    string `yaml:"bucket"`
	UseSSL    bool   `yaml:"use_ssl"`
}

type JWTConfig struct {
	SecretKey       string `yaml:"secret_key"`
	AccessTokenExp  int    `yaml:"access_token_expire"`
	RefreshTokenExp int    `yaml:"refresh_token_expire"`
}

type UploadConfig struct {
	MaxSize      int64    `yaml:"max_size"`
	AllowedTypes []string `yaml:"allowed_types"`
}

type CreatorLevelConfig struct {
	Name           string  `yaml:"name"`
	DownloadShare  int     `yaml:"download_share"`
	MinUploads     int     `yaml:"min_uploads"`
	MinDownloads   int     `yaml:"min_downloads"`
	InvitationOnly bool    `yaml:"invitation_only"`
}

type CreatorConfig struct {
	Levels map[string]CreatorLevelConfig `yaml:"levels"`
}

type ReviewConfig struct {
	AutoReviewEnabled  bool    `yaml:"auto_review_enabled"`
	NSFWThreshold      float64 `yaml:"nsfw_threshold"`
	ViolenceThreshold  float64 `yaml:"violence_threshold"`
	RegularReviewHours int     `yaml:"regular_review_hours"`
	ExpressReviewHours int     `yaml:"express_review_hours"`
}

type WithdrawalConfig struct {
	MinAmount       int     `yaml:"min_amount"`
	FeeRate         float64 `yaml:"fee_rate"`
	AutoReviewLimit int     `yaml:"auto_review_limit"`
}

func LoadConfig() (*Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/config.yaml"
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// 从环境变量覆盖配置
	if port := os.Getenv("SERVER_PORT"); port != "" {
		cfg.Server.Port = port
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		cfg.Database.URL = dbURL
	}

	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		cfg.Redis.URL = redisURL
	}

	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		cfg.JWT.SecretKey = jwtSecret
	}

	return &cfg, nil
}

func (c *Config) IsProduction() bool {
	return c.Server.Mode == "release"
}

func (c *Config) GetAccessTokenExpMinutes() int {
	return c.JWT.AccessTokenExp
}

func (c *Config) GetRefreshTokenExpMinutes() int {
	return c.JWT.RefreshTokenExp
}

func (c *Config) GetMaxUploadSize() int64 {
	if c.Upload.MaxSize == 0 {
		return 524288000 // default 500MB
	}
	return c.Upload.MaxSize
}

func (c *Config) GetCreatorLevel(level int) (*CreatorLevelConfig, error) {
	key := fmt.Sprintf("l%d", level)
	if cfg, ok := c.Creator.Levels[key]; ok {
		return &cfg, nil
	}
	return nil, fmt.Errorf("invalid creator level: %d", level)
}

func (c *Config) GetWithdrawalFeeRate() float64 {
	if c.Withdrawal.FeeRate == 0 {
		return 0.05 // default 5%
	}
	return c.Withdrawal.FeeRate
}

func (c *Config) GetWithdrawalMinAmount() int {
	if c.Withdrawal.MinAmount == 0 {
		return 50 // default 50 CNY
	}
	return c.Withdrawal.MinAmount
}

func (c *Config) IsAutoReviewEnabled() bool {
	return c.Review.AutoReviewEnabled
}

func (c *Config) GetNSFWThreshold() float64 {
	if c.Review.NSFWThreshold == 0 {
		return 0.6
	}
	return c.Review.NSFWThreshold
}

func (c *Config) GetViolenceThreshold() float64 {
	if c.Review.ViolenceThreshold == 0 {
		return 0.6
	}
	return c.Review.ViolenceThreshold
}

func (c *Config) GetDBDriver() string {
	if c.Database.URL == "" {
		return "sqlite"
	}
	
	if len(c.Database.URL) > 10 && c.Database.URL[:10] == "postgres://" {
		return "postgres"
	}
	
	if len(c.Database.URL) > 6 && c.Database.URL[:6] == "sqlite" {
		return "sqlite"
	}
	
	return "sqlite" // default to sqlite
}
