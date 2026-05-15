package handler

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/novanexus/novanexus/pkg/errcode"
	"github.com/novanexus/novanexus/pkg/images"
	"github.com/novanexus/novanexus/pkg/middleware"
	"github.com/novanexus/novanexus/pkg/objectstorage"
)

// UploadHandler 文件上传/下载处理器。
type UploadHandler struct {
	storage *objectstorage.Client
}

// NewUploadHandler 创建上传处理器。
func NewUploadHandler(storage *objectstorage.Client) *UploadHandler {
	return &UploadHandler{storage: storage}
}

// UploadImage 上传图片：原图 + 缩略图 + BlurHash。
func (h *UploadHandler) UploadImage(ctx context.Context, c *app.RequestContext) {
	uid, exists := c.Get("user_id")
	if !exists {
		middleware.Error(ctx, c, errcode.Unauthorized, "login required")
		return
	}
	userID := uid.(int64)

	file, err := c.FormFile("file")
	if err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, "missing file field")
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
	default:
		middleware.Error(ctx, c, errcode.InvalidParam, "unsupported image format: "+ext)
		return
	}

	if file.Size > 10*1024*1024 {
		middleware.Error(ctx, c, errcode.InvalidParam, "file too large (max 10MB)")
		return
	}

	src, err := file.Open()
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, "failed to open file")
		return
	}
	defer src.Close()

	rawData, err := io.ReadAll(src)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, "failed to read file")
		return
	}

	// 图片处理：缩略图 + BlurHash
	result, err := images.Process(rawData)
	if err != nil {
		middleware.Error(ctx, c, errcode.InvalidParam, "image decode failed: "+err.Error())
		return
	}

	baseName := fmt.Sprintf("img/%d/%d", userID, time.Now().UnixNano())

	// 上传原图
	origName := baseName + "_o." + result.Format
	origURL, err := h.storage.Upload(ctx, origName, bytes.NewReader(result.OriginalData), int64(len(result.OriginalData)), "image/"+result.Format)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, "upload original failed")
		return
	}

	// 上传缩略图
	thumbName := baseName + "_t.jpg"
	thumbURL, err := h.storage.Upload(ctx, thumbName, bytes.NewReader(result.ThumbData), int64(len(result.ThumbData)), "image/jpeg")
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, "upload thumbnail failed")
		return
	}

	c.JSON(200, map[string]interface{}{
		"code": 0,
		"msg":  "ok",
		"data": map[string]interface{}{
			"thumb_url":    fmt.Sprintf("/api/v1/files/%s", thumbURL),
			"original_url": fmt.Sprintf("/api/v1/files/%s", origURL),
			"blur_hash":    result.BlurHash,
			"width":        result.Width,
			"height":       result.Height,
			"size":         result.Size,
			"format":       result.Format,
		},
	})
}

// Download 从 RustFS 下载文件。
func (h *UploadHandler) Download(ctx context.Context, c *app.RequestContext) {
	objectName := c.Param("filepath")
	reader, err := h.storage.Download(ctx, objectName)
	if err != nil {
		middleware.Error(ctx, c, errcode.NotFound, "file not found")
		return
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		middleware.Error(ctx, c, errcode.InternalError, "read failed")
		return
	}

	ext := strings.ToLower(filepath.Ext(objectName))
	contentType := "application/octet-stream"
	switch ext {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".gif":
		contentType = "image/gif"
	case ".webp":
		contentType = "image/webp"
	}

	c.Data(200, contentType, data)
}
