package covers

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
)

func readImage(file io.Reader) ([]byte, error) {
	const limit = 5 << 20
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("image too large")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") ||
		cfg.Height <= 0 || cfg.Width <= 0 || cfg.Width > 16_000_000/cfg.Height {
		return nil, errors.New("invalid image dimensions or format")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return nil, err
	}
	return data, nil
}
