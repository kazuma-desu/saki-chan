package demo

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

type book struct {
	path  string
	pages int
	hue   color.RGBA
	cbz   bool
	seed  int
}

var books = []book{
	{path: "Hoshi no Tabi/Hoshi no Tabi v01", pages: 8, hue: color.RGBA{48, 72, 140, 255}, seed: 1},
	{path: "Hoshi no Tabi/Hoshi no Tabi v02.cbz", pages: 8, hue: color.RGBA{60, 90, 160, 255}, cbz: true, seed: 2},
	{path: "Hoshi no Tabi/Extras/Hoshi no Tabi v01 (repack).cbz", pages: 8, hue: color.RGBA{48, 72, 140, 255}, cbz: true, seed: 1},
	{path: "Clockwork Garden/Clockwork Garden c001", pages: 6, hue: color.RGBA{120, 80, 40, 255}, seed: 3},
	{path: "Clockwork Garden/Clockwork Garden c002", pages: 6, hue: color.RGBA{140, 96, 48, 255}, seed: 4},
	{path: "Clockwork Garden/Clockwork Garden c003.cbz", pages: 7, hue: color.RGBA{150, 104, 56, 255}, cbz: true, seed: 5},
	{path: "[Moonlit Circle (Aoi Sora)] Summer Letters (2019) [English].cbz", pages: 10, hue: color.RGBA{170, 60, 90, 255}, cbz: true, seed: 6},
	{path: "Paper Lanterns v01 (2021).cbz", pages: 5, hue: color.RGBA{40, 120, 100, 255}, cbz: true, seed: 7},
}

func Build(root string) error {
	for _, b := range books {
		target := filepath.Join(root, filepath.FromSlash(b.path))
		if _, err := os.Stat(target); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}

		pages := make([][]byte, b.pages)
		for i := range pages {
			img, err := page(b.hue, b.seed, i+1)
			if err != nil {
				return err
			}
			pages[i] = img
		}

		if b.cbz {
			if err := writeCBZ(target, pages); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(target, 0o750); err != nil {
			return err
		}
		for i, p := range pages {
			if err := os.WriteFile(filepath.Join(target, fmt.Sprintf("%03d.png", i+1)), p, 0o600); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeCBZ(target string, pages [][]byte) error {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for i, p := range pages {
		f, err := w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("%03d.png", i+1), Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err := f.Write(p); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}

	return os.WriteFile(target, buf.Bytes(), 0o600)
}

var digits = [10][7]bool{
	{true, true, true, false, true, true, true},
	{false, false, true, false, false, true, false},
	{true, false, true, true, true, false, true},
	{true, false, true, true, false, true, true},
	{false, true, true, true, false, true, false},
	{true, true, false, true, false, true, true},
	{true, true, false, true, true, true, true},
	{true, false, true, false, false, true, false},
	{true, true, true, true, true, true, true},
	{true, true, true, true, false, true, true},
}

func page(hue color.RGBA, seed, number int) ([]byte, error) {
	const w, h = 480, 680
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	paper := color.RGBA{245, 240, 230, 255}
	fill(img, 0, 0, w, h, paper)
	fill(img, 24, 24, w-24, h-24, hue)
	fill(img, 40, 40, w-40, h-40, paper)

	for panel := 0; panel < 3; panel++ {
		y := 60 + panel*190
		shade := color.RGBA{hue.R + uint8(seed*9+panel*20), hue.G, hue.B + uint8(number*7), 255} // #nosec G115 -- demo hues from a small fixed seed table
		fill(img, 60, y, w-60, y+170, shade)
	}

	text := fmt.Sprint(number)
	x := w/2 - len(text)*30
	for _, ch := range text {
		segment(img, x, h/2-50, digits[ch-'0'], paper)
		x += 60
	}

	var out bytes.Buffer
	err := png.Encode(&out, img)

	return out.Bytes(), err
}

func segment(img *image.RGBA, x, y int, on [7]bool, c color.RGBA) {
	const l, t = 40, 8
	bars := [7][4]int{
		{x, y, x + l, y + t},
		{x, y, x + t, y + l},
		{x + l - t, y, x + l, y + l},
		{x, y + l - t/2, x + l, y + l + t/2},
		{x, y + l, x + t, y + 2*l},
		{x + l - t, y + l, x + l, y + 2*l},
		{x, y + 2*l - t, x + l, y + 2*l},
	}
	for i, b := range bars {
		if on[i] {
			fill(img, b[0], b[1], b[2], b[3], c)
		}
	}
}

func fill(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}
