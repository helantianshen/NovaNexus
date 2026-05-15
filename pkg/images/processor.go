package images

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif" // 注册 GIF 解码器
	"image/jpeg"
	_ "image/png" // 注册 PNG 解码器

	"github.com/buckket/go-blurhash"
	"github.com/disintegration/imaging"
)

// ThumbnailMaxWidth 缩略图最大宽度。
const ThumbnailMaxWidth = 200

// ProcessResult 图片处理结果。
type ProcessResult struct {
	OriginalData []byte
	ThumbData    []byte
	BlurHash     string
	Width        int
	Height       int
	Size         int64
	Format       string
}

// Process 处理上传的图片：解码、生成缩略图、计算 BlurHash。
func Process(rawData []byte) (*ProcessResult, error) {
	// 解码原图
	img, format, err := image.Decode(bytes.NewReader(rawData))
	if err != nil {
		return nil, fmt.Errorf("图片解码失败: %w", err)
	}
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// 生成缩略图（等比例缩放，宽度不超过 200px）
	thumb := imaging.Fit(img, ThumbnailMaxWidth, ThumbnailMaxWidth, imaging.Lanczos)

	// 缩略图编码为 JPEG（体积小）
	var thumbBuf bytes.Buffer
	if err := jpeg.Encode(&thumbBuf, thumb, &jpeg.Options{Quality: 70}); err != nil {
		return nil, fmt.Errorf("缩略图编码失败: %w", err)
	}

	// 基于缩略图计算 BlurHash（组件数 4x3，适合聊天列表缩略图尺寸）
	bh, err := blurhash.Encode(4, 3, thumb)
	if err != nil {
		// BlurHash 失败不阻塞主流程
		bh = ""
	}

	formatStr := format
	if formatStr == "jpeg" {
		formatStr = "jpg"
	}

	return &ProcessResult{
		OriginalData: rawData,
		ThumbData:    thumbBuf.Bytes(),
		BlurHash:     bh,
		Width:        width,
		Height:       height,
		Size:         int64(len(rawData)),
		Format:       formatStr,
	}, nil
}
