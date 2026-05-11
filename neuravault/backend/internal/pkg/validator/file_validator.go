package validator

import (
	"io"
	"mime/multipart"
	"net/http"
)

// FileValidator 文件验证器
type FileValidator struct {
	allowedTypes map[string][]string // MIME 类型白名单
	maxSizes     map[string]int64    // 每种类型的最大大小
}

// NewFileValidator 创建文件验证器
func NewFileValidator() *FileValidator {
	return &FileValidator{
		allowedTypes: map[string][]string{
			"image": {"image/jpeg", "image/png", "image/gif", "image/webp", "image/svg+xml"},
			"video": {"video/mp4", "video/quicktime", "video/webm"},
			"audio": {"audio/mpeg", "audio/wav", "audio/flac", "audio/ogg"},
			"model3d": {"model/obj", "model/gltf+json", "model/gltf-binary", "model/stl"},
			"document": {"text/plain", "application/json"},
		},
		maxSizes: map[string]int64{
			"image":     50 * 1024 * 1024,    // 50MB
			"video":     500 * 1024 * 1024,   // 500MB
			"audio":     50 * 1024 * 1024,    // 50MB
			"model3d":   200 * 1024 * 1024,   // 200MB
			"document":  1 * 1024 * 1024,     // 1MB
		},
	}
}

// Validate 验证文件
func (v *FileValidator) Validate(file multipart.File, assetType string) error {
	// 检查文件类型
	header := make([]byte, 512)
	_, err := file.Read(header)
	if err != nil {
		return err
	}
	
	// 重置文件指针
	_, err = file.Seek(0, 0)
	if err != nil {
		return err
	}
	
	// 检测 MIME 类型
	mimeType := http.DetectContentType(header)
	
	// 检查是否在白名单中
	allowedTypes, ok := v.allowedTypes[assetType]
	if !ok {
		return ErrInvalidAssetType
	}
	
	allowed := false
	for _, t := range allowedTypes {
		if mimeType == t {
			allowed = true
			break
		}
	}
	
	if !allowed {
		return ErrInvalidFileType
	}
	
	// 检查文件大小
	maxSize, ok := v.maxSizes[assetType]
	if !ok {
		return ErrInvalidAssetType
	}
	
	// 读取整个文件来检查大小（注：对于大文件可能效率较低）
	content, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	
	if int64(len(content)) > maxSize {
		return ErrFileTooLarge
	}
	
	return nil
}

// GetMaxSize 获取指定类型的最大文件大小
func (v *FileValidator) GetMaxSize(assetType string) int64 {
	if size, ok := v.maxSizes[assetType]; ok {
		return size
	}
	return 50 * 1024 * 1024 // 默认 50MB
}
