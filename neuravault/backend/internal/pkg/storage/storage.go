package storage

import (
	"io"
	"mime/multipart"
)

// FileStorage 文件存储接口
type FileStorage interface {
	// Upload 上传文件
	Upload(file multipart.File, path string) (string, error)
	// Download 下载文件
	Download(path string) (io.ReadCloser, error)
	// Delete 删除文件
	Delete(path string) error
	// GetURL 获取文件访问 URL
	GetURL(path string, expireSeconds int64) (string, error)
	// Exists 检查文件是否存在
	Exists(path string) (bool, error)
}

// StorageType 存储类型
type StorageType string

const (
	StorageTypeLocal   StorageType = "local"
	StorageTypeMinIO   StorageType = "minio"
	StorageTypeS3      StorageType = "s3"
)

// Config 存储配置
type Config struct {
	Type        StorageType
	LocalDir    string
	MinIOEndpoint string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOBucket string
	MinIOUseSSL bool
}
