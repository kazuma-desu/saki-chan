package covers

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestReadImageChecksContentAndBoundsBeforeServing(t *testing.T) {
	var valid, photo, huge bytes.Buffer
	small := image.NewGray(image.Rect(0, 0, 4, 4))
	if err := png.Encode(&valid, small); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&photo, small, nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&huge, image.NewGray(image.Rect(0, 0, 4001, 4000))); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{valid.Bytes(), photo.Bytes()} {
		got, err := readImage(bytes.NewReader(data))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("valid cover did not round trip: %v", err)
		}
	}
	for name, data := range map[string][]byte{
		"script":     []byte("<svg onload='alert(1)'/>"),
		"truncated":  valid.Bytes()[:valid.Len()-10],
		"dimensions": huge.Bytes(),
		"size":       append(valid.Bytes(), make([]byte, 5<<20)...),
	} {
		if _, err := readImage(bytes.NewReader(data)); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
