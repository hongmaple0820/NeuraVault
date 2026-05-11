package storage

import (
	"context"
	"io"
	"mime/multipart"
	"net/url"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIOStorage MinIO 对象存储
type MinIOStorage struct {
	client *minio.Client
	bucket string
}

func NewMinIOStorage(endpoint, accessKeyID, secretAccessKey, bucket string, useSSL bool) (*MinIOStorage, error) {
	// 初始化 MinIO 客户端
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	// 检查 bucket 是否存在，不存在则创建
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}

	if !exists {
		err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, err
		}
	}

	// 设置 bucket 为公开读
	policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + bucket + `/*"]}]}`
	err = client.SetBucketPolicy(ctx, bucket, policy)
	if err != nil {
		return nil, err
	}

	return &MinIOStorage{
		client: client,
		bucket: bucket,
	}, nil
}

func (s *MinIOStorage) Upload(file multipart.File, path string) (string, error) {
	ctx := context.Background()
	
	// 使用 -1 表示未知大小，让 MinIO 自动处理
	info, err := s.client.PutObject(ctx, s.bucket, path, file, -1, minio.PutObjectOptions{
		ContentType: getContentType(path),
	})
	if err != nil {
		return "", err
	}
	
	return info.Key, nil
}

func (s *MinIOStorage) Download(path string) (io.ReadCloser, error) {
	ctx := context.Background()
	
	obj, err := s.client.GetObject(ctx, s.bucket, path, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	
	return obj, nil
}

func (s *MinIOStorage) Delete(path string) error {
	ctx := context.Background()
	return s.client.RemoveObject(ctx, s.bucket, path, minio.RemoveObjectOptions{})
}

func (s *MinIOStorage) GetURL(path string, expireSeconds int64) (string, error) {
	ctx := context.Background()
	
	// 生成预签名 URL
	reqParams := make(url.Values)
	url, err := s.client.PresignedGetObject(ctx, s.bucket, path, time.Duration(expireSeconds)*time.Second, reqParams)
	if err != nil {
		return "", err
	}
	
	return url.String(), nil
}

func (s *MinIOStorage) Exists(path string) (bool, error) {
	ctx := context.Background()
	_, err := s.client.StatObject(ctx, s.bucket, path, minio.StatObjectOptions{})
	if err != nil {
		if err.(minio.ErrorResponse).Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// getContentType 根据文件扩展名获取 Content-Type
func getContentType(path string) string {
	ext := filepath.Ext(path)
	contentTypes := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".gif":  "image/gif",
		".webp": "image/webp",
		".svg":  "image/svg+xml",
		".mp4":  "video/mp4",
		".mov":  "video/quicktime",
		".webm": "video/webm",
		".mp3":  "audio/mpeg",
		".wav":  "audio/wav",
		".flac": "audio/flac",
		".obj":  "model/obj",
		".fbx":  "application/octet-stream",
		".gltf": "model/gltf+json",
		".glb":  "model/gltf-binary",
		".stl":  "model/stl",
		".txt":  "text/plain",
		".json": "application/json",
	}
	
	if ct, ok := contentTypes[ext]; ok {
		return ct
	}
	
	return "application/octet-stream"
}
