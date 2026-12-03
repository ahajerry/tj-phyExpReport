package render

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
)

// ValidateJPEG bounds the allocation before decoding the complete upload.
// All entry points accept the same already-oriented JPEG that the browser previews.
func ValidateJPEG(ctx context.Context, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(data) == 0 || len(data) > 8<<20 {
		return fmt.Errorf("JPEG 文件须为 1 字节至 8 MiB")
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("请上传有效的 JPEG 图片")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 3000 || cfg.Height > 3600 {
		return fmt.Errorf("JPEG 图片尺寸上限为 3000 × 3600")
	}
	if _, err = jpeg.Decode(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("JPEG 图片不完整或损坏")
	}
	return ctx.Err()
}

func prepareImages(ctx context.Context, archive, work string) ([]string, error) {
	entries, err := os.ReadDir(archive)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(filepath.Join(archive, entry.Name()))
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("original_%02d.jpg", len(files)+1)
		if err := os.WriteFile(filepath.Join(work, name), data, 0600); err != nil {
			return nil, err
		}
		files = append(files, name)
	}
	return files, nil
}
