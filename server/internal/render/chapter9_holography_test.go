package render

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"phyexp/server/internal/domain"
	"testing"
)

func TestHolographyStageImages(t *testing.T) {
	if os.Getenv("REPORT_TEST_PDF") != "1" {
		t.Skip("requires Typst and image converter")
	}
	raw, err := os.ReadFile("../../testdata/chapter9-reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ Payload domain.Payload }
	if err = json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	var p domain.Payload
	for _, c := range cases {
		if c.Payload.ExperimentID == "digital-holography" {
			p = c.Payload
			break
		}
	}
	p.ReportInfo = map[string]string{"student": "合成附件排版测试（非实验结果）"}
	p.SourceTables = []domain.Table{{Title: "合成附件顺序核对", Headers: []string{"阶段", "标识"}, Rows: [][]string{{"1–4", "分别对应四阶段"}, {"5", "附加签字记录"}}}}
	archive := t.TempDir()
	for i := 0; i < 5; i++ {
		im := image.NewRGBA(image.Rect(0, 0, 320, 180))
		for y := 0; y < 180; y++ {
			for x := 0; x < 320; x++ {
				v := uint8((x + y + i*40) % 256)
				im.Set(x, y, color.RGBA{v, uint8(i * 40), 255 - v, 255})
			}
		}
		var b bytes.Buffer
		if err = png.Encode(&b, im); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(archive, fmt.Sprintf("stage-%02d.png", i+1)), b.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
	dir, _ := filepath.Abs("../../../typst/templates")
	r := Renderer{TemplateDir: dir, WorkDir: t.TempDir(), FontDir: os.Getenv("REPORT_FONT_DIR")}
	artifacts, err := r.Render(context.Background(), p, archive, func(int, string) {})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(artifacts.SourceZIP), int64(len(artifacts.SourceZIP)))
	if err != nil {
		t.Fatal(err)
	}
	var files = map[string][]byte{}
	for _, f := range zr.File {
		reader, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		files[f.Name], err = io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	var data templateData
	if err = json.Unmarshal(files["data.json"], &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Images) != 5 {
		t.Fatal("stage/extra image lost")
	}
	if output := os.Getenv("REPORT_TEST_OUTPUT"); output != "" {
		out := filepath.Join(output, "digital-holography-images")
		if err = os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
		files["report.pdf"] = artifacts.PDF
		for name, b := range files {
			if err = os.WriteFile(filepath.Join(out, name), b, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
