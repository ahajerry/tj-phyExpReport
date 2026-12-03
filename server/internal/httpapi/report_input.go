package httpapi

import (
	"context"
	"fmt"

	"phyexp/server/internal/domain"
	"phyexp/server/internal/experiments"
	"phyexp/server/internal/render"
)

func validateReport(p domain.Payload, imageCount int) error {
	if r := p.UltrasoundRecords; r != nil {
		for _, echo := range r.Echoes {
			if echo.Attachment != nil && (*echo.Attachment < 1 || *echo.Attachment > imageCount) {
				return fmt.Errorf("回波记录引用的附件不存在")
			}
		}
	}
	_, normalized, err := experiments.Calculate(p)
	if err != nil {
		return err
	}
	return render.ValidateTables(normalized.SourceTables)
}

func importReport(experiment, name string, content []byte, info map[string]string) (domain.Payload, error) {
	p, err := experiments.Import(experiment, name, content)
	if err != nil {
		return p, err
	}
	if p.ReportInfo == nil {
		p.ReportInfo = map[string]string{}
	}
	for key, value := range info {
		if value != "" {
			p.ReportInfo[key] = value
		}
	}
	return p, nil
}

func reportImage(ctx context.Context, content []byte, index int) (domain.Image, error) {
	if err := render.ValidateJPEG(ctx, content); err != nil {
		return domain.Image{}, err
	}
	return domain.Image{Name: fmt.Sprintf("%02d_image.jpg", index), Content: content}, nil
}
