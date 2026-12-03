package render

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"phyexp/server/internal/domain"
	"testing"
)

// Exercise pagination, independent row counts, missing bottom echoes and a real
// waveform attachment in one report. Its source must reproduce the same PDF.
func TestUltrasoundLongReport(t *testing.T) {
	if os.Getenv("REPORT_TEST_PDF") != "1" {
		t.Skip("set REPORT_TEST_PDF=1 for Typst")
	}
	b, err := os.ReadFile("../../testdata/web-samples.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples map[string]domain.Payload
	if err = json.Unmarshal(b, &samples); err != nil {
		t.Fatal(err)
	}
	p := samples[domain.UltrasoundID]
	for _, key := range []string{"aluminum_thickness_mm", "aluminum_first_bottom_us", "aluminum_bottom_interval_us", "defect_echo_us", "defect_thickness_mm", "defect_bottom_echo_us"} {
		value := p.Data[key][0]
		for i := 1; i < 60; i++ {
			p.Data[key] = append(p.Data[key], value)
		}
	}
	p.Data["defect_bottom_echo_us"][59] = ""
	index := 1
	p.UltrasoundRecords = &domain.UltrasoundRecords{Settings: map[string]domain.UltrasoundSettings{"steel": {ComparisonLevelV: "0.40", PickMethod: "F"}}, Echoes: []domain.UltrasoundEcho{{Group: "defect", Row: 60, Kind: "defect", Attachment: &index, AmplitudeV: "0.800"}}}
	archive := t.TempDir()
	jpg, err := os.ReadFile("../../testdata/images/sample.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(archive, "01.jpg"), jpg, 0600); err != nil {
		t.Fatal(err)
	}
	templates, err := filepath.Abs("../../../typst/templates")
	if err != nil {
		t.Fatal(err)
	}
	fonts, err := filepath.Abs("../../../typst/fonts")
	if err != nil {
		t.Fatal(err)
	}
	r := Renderer{TemplateDir: templates, WorkDir: t.TempDir(), FontDir: fonts}
	artifacts, err := r.Render(context.Background(), p, archive, func(int, string) {})
	if err != nil {
		t.Fatal(err)
	}
	if output := os.Getenv("REPORT_TEST_OUTPUT"); output != "" {
		longReport := filepath.Join(output, "solid-ultrasound-defects-60rows")
		if err := os.MkdirAll(longReport, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(longReport, "report.pdf"), artifacts.PDF, 0600); err != nil {
			t.Fatal(err)
		}
	}
	z, err := zip.NewReader(bytes.NewReader(artifacts.SourceZIP), int64(len(artifacts.SourceZIP)))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, entry := range z.File {
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		if entry.Name == "data.json" {
			var compiled templateData
			if err = json.Unmarshal(data, &compiled); err != nil {
				t.Fatal(err)
			}
			if len(compiled.Images) != 1 || compiled.UltrasoundRecords.Echoes[0].AmplitudeV != "0.800" || compiled.Fields["bottom_thickness_mm_60"] != "" || compiled.Fields["defect_depth_mm_60"] == "" {
				t.Fatal("wrong records or computed fields in bundle")
			}
		}
		if !filepath.IsLocal(entry.Name) {
			t.Fatal("invalid source path")
		}
		if err = os.WriteFile(filepath.Join(dir, entry.Name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("typst", "compile", "--root", ".", "--ignore-system-fonts", "--font-path", fonts, "--creation-timestamp", "0", "report.typ", "recompiled.pdf")
	cmd.Dir = dir
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, log)
	}
	pdf, err := os.ReadFile(filepath.Join(dir, "recompiled.pdf"))
	if err != nil || !bytes.Equal(pdf, artifacts.PDF) {
		t.Fatal("source did not reproduce the PDF", err)
	}
}
