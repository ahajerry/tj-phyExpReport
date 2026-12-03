package render

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestJPEGContract(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("../../testdata/images", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	valid := read("sample.jpg")
	ctx := context.Background()
	if err := ValidateJPEG(ctx, valid); err != nil {
		t.Fatal(err)
	}
	var wide bytes.Buffer
	if err := jpeg.Encode(&wide, image.NewGray(image.Rect(0, 0, 3001, 1)), nil); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]byte{read("sample.png"), valid[:len(valid)/2], wide.Bytes(), make([]byte, (8<<20)+1)} {
		if err := ValidateJPEG(ctx, invalid); err == nil {
			t.Fatal("accepted invalid JPEG")
		}
	}
	src, dest := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "01_image.jpg"), valid, 0600); err != nil {
		t.Fatal(err)
	}
	names, err := prepareImages(ctx, src, dest)
	if err != nil || len(names) != 1 {
		t.Fatalf("prepareImages: %v %v", names, err)
	}
	copied, err := os.ReadFile(filepath.Join(dest, names[0]))
	if err != nil || !bytes.Equal(valid, copied) {
		t.Fatal("render changed the JPEG")
	}
}
