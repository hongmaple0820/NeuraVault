package storage

import (
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

// LocalStorage 本地文件存储
type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	// 创建基础目录
	os.MkdirAll(baseDir, 0755)
	return &LocalStorage{baseDir: baseDir}
}

func (s *LocalStorage) Upload(file multipart.File, path string) (string, error) {
	// 创建完整路径
	fullPath := filepath.Join(s.baseDir, path)
	
	// 创建目录
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	
	// 创建文件
	dst, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()
	
	// 复制内容
	_, err = io.Copy(dst, file)
	if err != nil {
		return "", err
	}
	
	return fullPath, nil
}

func (s *LocalStorage) Download(path string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.baseDir, path)
	return os.Open(fullPath)
}

func (s *LocalStorage) Delete(path string) error {
	fullPath := filepath.Join(s.baseDir, path)
	return os.Remove(fullPath)
}

func (s *LocalStorage) GetURL(path string, expireSeconds int64) (string, error) {
	// 本地存储返回相对路径
	return "/uploads/" + path, nil
}

func (s *LocalStorage) Exists(path string) (bool, error) {
	fullPath := filepath.Join(s.baseDir, path)
	_, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
