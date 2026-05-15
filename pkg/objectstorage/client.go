package objectstorage

import (
	"context"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client RustFS / S3 兼容对象存储客户端。
type Client struct {
	mc     *minio.Client
	bucket string
}

// NewClient 创建对象存储客户端。
func NewClient(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*Client, error) {
	mc, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("连接 RustFS 失败: %w", err)
	}

	exists, err := mc.BucketExists(context.Background(), bucket)
	if err != nil {
		return nil, fmt.Errorf("检查 Bucket 失败: %w", err)
	}
	if !exists {
		if err := mc.MakeBucket(context.Background(), bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("创建 Bucket 失败: %w", err)
		}
		log.Printf("[RustFS] Bucket %q 已创建", bucket)
	}
	log.Printf("[RustFS] 对象存储已连接, bucket=%s, endpoint=%s", bucket, endpoint)
	return &Client{mc: mc, bucket: bucket}, nil
}

// Upload 上传文件到对象存储，返回访问 URL。
func (c *Client) Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) (string, error) {
	opts := minio.PutObjectOptions{
		ContentType: contentType,
	}
	_, err := c.mc.PutObject(ctx, c.bucket, objectName, reader, size, opts)
	if err != nil {
		return "", fmt.Errorf("上传失败: %w", err)
	}
	// 返回对象存储内的路径，后续可拼接为外部 URL
	return objectName, nil
}

// Download 从对象存储下载文件。
func (c *Client) Download(ctx context.Context, objectName string) (io.ReadCloser, error) {
	obj, err := c.mc.GetObject(ctx, c.bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("下载失败: %w", err)
	}
	return obj, nil
}

// GenerateObjectName 根据用户 ID 和时间戳生成唯一文件名。
func GenerateObjectName(userID int64, originalName string) string {
	ext := filepath.Ext(originalName)
	if ext == "" {
		ext = ".jpg"
	}
	return fmt.Sprintf("img/%d/%d%s", userID, time.Now().UnixNano(), ext)
}
