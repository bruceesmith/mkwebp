package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"testing"

	xwebp "golang.org/x/image/webp"
)

func TestParseRatio(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{name: "21:9 widescreen", input: "21:9", want: 21.0 / 9.0},
		{name: "4:5 portrait", input: "4:5", want: 0.8},
		{name: "whitespace trimmed", input: " 16 : 9 ", want: 16.0 / 9.0},
		{name: "decimal values", input: "2.39:1", want: 2.39},
		{name: "missing colon", input: "16x9", wantErr: true},
		{name: "too many colons", input: "16:9:1", wantErr: true},
		{name: "zero width", input: "0:9", wantErr: true},
		{name: "negative height", input: "16:-9", wantErr: true},
		{name: "non-numeric", input: "wide:tall", wantErr: true},
		{name: "empty string", input: "", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRatio(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseRatio(%q) expected error, got nil (value %v)", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseRatio(%q) unexpected error: %v", tc.input, err)
			}
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("parseRatio(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseFocal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantX   float64
		wantY   float64
		wantErr bool
	}{
		{name: "center default", input: "0.5,0.5", wantX: 0.5, wantY: 0.5},
		{name: "top-left corner", input: "0,0", wantX: 0.0, wantY: 0.0},
		{name: "bottom-right corner", input: "1,1", wantX: 1.0, wantY: 1.0},
		{name: "whitespace trimmed", input: " 0.35 , 0.75 ", wantX: 0.35, wantY: 0.75},
		{name: "missing comma", input: "0.5 0.5", wantErr: true},
		{name: "x below zero", input: "-0.1,0.5", wantErr: true},
		{name: "x above one", input: "1.01,0.5", wantErr: true},
		{name: "y below zero", input: "0.5,-0.01", wantErr: true},
		{name: "y above one", input: "0.5,1.5", wantErr: true},
		{name: "non-numeric", input: "left,top", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotX, gotY, err := parseFocal(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseFocal(%q) expected error, got nil (%v, %v)", tc.input, gotX, gotY)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseFocal(%q) unexpected error: %v", tc.input, err)
			}
			if math.Abs(gotX-tc.wantX) > 1e-9 || math.Abs(gotY-tc.wantY) > 1e-9 {
				t.Errorf("parseFocal(%q) = (%v, %v), want (%v, %v)", tc.input, gotX, gotY, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		v, lo, hi, want float64
	}{
		{5, 0, 10, 5},
		{-2, 0, 10, 0},
		{15, 0, 10, 10},
		{0, 0, 10, 0},
		{10, 0, 10, 10},
	}

	for _, tc := range tests {
		if got := clamp(tc.v, tc.lo, tc.hi); got != tc.want {
			t.Errorf("clamp(%v, %v, %v) = %v, want %v", tc.v, tc.lo, tc.hi, got, tc.want)
		}
	}
}

// makeCornerPattern creates a 4x2 image with distinct colors in each corner:
// (0,0)=Red, (3,0)=Green, (0,1)=Blue, (3,1)=White
func makeCornerPattern() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})                 // top-left: Red
	img.SetNRGBA(3, 0, color.NRGBA{G: 255, A: 255})                 // top-right: Green
	img.SetNRGBA(0, 1, color.NRGBA{B: 255, A: 255})                 // bottom-left: Blue
	img.SetNRGBA(3, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255}) // bottom-right: White
	return img
}

func TestApplyOrientation(t *testing.T) {
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	tests := []struct {
		orientation int
		wantW       int
		wantH       int
		wantTL      color.NRGBA
		wantTR      color.NRGBA
		wantBL      color.NRGBA
		wantBR      color.NRGBA
	}{
		{orientation: 1, wantW: 4, wantH: 2, wantTL: red, wantTR: green, wantBL: blue, wantBR: white},
		{orientation: 2, wantW: 4, wantH: 2, wantTL: green, wantTR: red, wantBL: white, wantBR: blue},
		{orientation: 3, wantW: 4, wantH: 2, wantTL: white, wantTR: blue, wantBL: green, wantBR: red},
		{orientation: 4, wantW: 4, wantH: 2, wantTL: blue, wantTR: white, wantBL: red, wantBR: green},
		{orientation: 5, wantW: 2, wantH: 4, wantTL: red, wantTR: blue, wantBL: green, wantBR: white},
		{orientation: 6, wantW: 2, wantH: 4, wantTL: blue, wantTR: red, wantBL: white, wantBR: green},
		{orientation: 7, wantW: 2, wantH: 4, wantTL: white, wantTR: green, wantBL: blue, wantBR: red},
		{orientation: 8, wantW: 2, wantH: 4, wantTL: green, wantTR: white, wantBL: red, wantBR: blue},
		{orientation: 99, wantW: 4, wantH: 2, wantTL: red, wantTR: green, wantBL: blue, wantBR: white},
	}

	for _, tc := range tests {
		t.Run("orientation_"+string(rune('0'+tc.orientation%10)), func(t *testing.T) {
			src := makeCornerPattern()
			got := applyOrientation(src, tc.orientation)
			b := got.Bounds()

			if b.Dx() != tc.wantW || b.Dy() != tc.wantH {
				t.Fatalf("orientation %d: got dimensions %dx%d, want %dx%d",
					tc.orientation, b.Dx(), b.Dy(), tc.wantW, tc.wantH)
			}

			checks := []struct {
				label string
				x, y  int
				want  color.NRGBA
			}{
				{"top-left", 0, 0, tc.wantTL},
				{"top-right", tc.wantW - 1, 0, tc.wantTR},
				{"bottom-left", 0, tc.wantH - 1, tc.wantBL},
				{"bottom-right", tc.wantW - 1, tc.wantH - 1, tc.wantBR},
			}

			for _, c := range checks {
				gotColor := color.NRGBAModel.Convert(got.At(b.Min.X+c.x, b.Min.Y+c.y)).(color.NRGBA)
				if gotColor != c.want {
					t.Errorf("orientation %d %s (%d,%d) = %+v, want %+v",
						tc.orientation, c.label, c.x, c.y, gotColor, c.want)
				}
			}
		})
	}
}

func TestCropToAspect(t *testing.T) {
	// Create a 1000x500 (2:1) image with a 10x10 bright red marker at (100, 250)
	// and a 10x10 bright blue marker at (900, 250) to verify focal-point anchoring.
	makeMarkerImage := func(w, h int) *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				img.SetNRGBA(x, y, color.NRGBA{R: 120, G: 120, B: 120, A: 255})
			}
		}
		// Left marker around x=100
		for y := h/2 - 5; y < h/2+5; y++ {
			for x := 95; x < 105; x++ {
				img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			}
		}
		// Right marker around x=900
		for y := h/2 - 5; y < h/2+5; y++ {
			for x := 895; x < 905; x++ {
				img.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
		return img
	}

	t.Run("unchanged when aspect already matches", func(t *testing.T) {
		src := makeMarkerImage(1000, 500)
		got := cropToAspect(src, 2.0, 0.5, 0.5)
		if got.Bounds().Dx() != 1000 || got.Bounds().Dy() != 500 {
			t.Fatalf("got %dx%d, want 1000x500", got.Bounds().Dx(), got.Bounds().Dy())
		}
	})

	t.Run("crop wider source to 1:1 square anchored left", func(t *testing.T) {
		src := makeMarkerImage(1000, 500)
		// 1:1 crop from 1000x500 -> 500x500 window. Focal x=0.0 clamps to [0..500].
		got := cropToAspect(src, 1.0, 0.0, 0.5)
		b := got.Bounds()
		if b.Dx() != 500 || b.Dy() != 500 {
			t.Fatalf("got %dx%d, want 500x500", b.Dx(), b.Dy())
		}
		// Left marker at original x=100 should be inside the crop at offset 100
		c := color.NRGBAModel.Convert(got.At(b.Min.X+100, b.Min.Y+250)).(color.NRGBA)
		if c.R != 255 || c.B != 0 {
			t.Errorf("expected red left marker at (100,250), got %+v", c)
		}
	})

	t.Run("crop wider source to 1:1 square anchored right", func(t *testing.T) {
		src := makeMarkerImage(1000, 500)
		// Focal x=1.0 clamps crop window to [500..1000].
		got := cropToAspect(src, 1.0, 1.0, 0.5)
		b := got.Bounds()
		if b.Dx() != 500 || b.Dy() != 500 {
			t.Fatalf("got %dx%d, want 500x500", b.Dx(), b.Dy())
		}
		// Right marker at original x=900 should now be at offset 400 inside [500..1000]
		c := color.NRGBAModel.Convert(got.At(b.Min.X+400, b.Min.Y+250)).(color.NRGBA)
		if c.B != 255 || c.R != 0 {
			t.Errorf("expected blue right marker at (400,250), got %+v", c)
		}
	})

	t.Run("crop taller source to 2:1 landscape", func(t *testing.T) {
		src := image.NewNRGBA(image.Rect(0, 0, 600, 900))
		got := cropToAspect(src, 2.0, 0.5, 0.25)
		b := got.Bounds()
		if b.Dx() != 600 || b.Dy() != 300 {
			t.Fatalf("got %dx%d, want 600x300", b.Dx(), b.Dy())
		}
	})
}

// writeJPEGWithOrientation encodes img as a JPEG and injects an EXIF APP1 segment
// containing the given Orientation tag value (1..8).
func writeJPEGWithOrientation(t *testing.T, path string, img image.Image, orientation uint16) {
	t.Helper()

	var rawJPEG bytes.Buffer
	if err := jpeg.Encode(&rawJPEG, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatalf("jpeg.Encode failed: %v", err)
	}
	b := rawJPEG.Bytes()
	if len(b) < 2 || b[0] != 0xFF || b[1] != 0xD8 {
		t.Fatalf("unexpected JPEG header")
	}

	// Build a minimal big-endian TIFF structure with 1 IFD0 entry (Tag 0x0112 = Orientation)
	var tiff bytes.Buffer
	tiff.WriteString("MM")                                    // Big-endian byte order
	_ = binary.Write(&tiff, binary.BigEndian, uint16(42))     // TIFF magic number
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8))      // Offset to 0th IFD
	_ = binary.Write(&tiff, binary.BigEndian, uint16(1))      // 1 directory entry
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0x0112)) // Tag: Orientation
	_ = binary.Write(&tiff, binary.BigEndian, uint16(3))      // Type: SHORT (uint16)
	_ = binary.Write(&tiff, binary.BigEndian, uint32(1))      // Count: 1
	_ = binary.Write(&tiff, binary.BigEndian, orientation)    // Value: orientation (left-aligned in 4-byte field)
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0))      // Padding to 4 bytes
	_ = binary.Write(&tiff, binary.BigEndian, uint32(0))      // Next IFD offset: 0

	// Wrap TIFF payload in EXIF APP1 marker (0xFFE1 + length + "Exif\x00\x00" + tiff)
	var app1 bytes.Buffer
	payloadLen := uint16(2 + 6 + tiff.Len())
	app1.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&app1, binary.BigEndian, payloadLen)
	app1.WriteString("Exif\x00\x00")
	app1.Write(tiff.Bytes())

	// Splice APP1 right after SOI (0xFFD8)
	var out bytes.Buffer
	out.Write(b[:2])
	out.Write(app1.Bytes())
	out.Write(b[2:])

	if err := os.WriteFile(path, out.Bytes(), 0o600); err != nil {
		t.Fatalf("os.WriteFile failed: %v", err)
	}
}

func TestLoadAndOrientImage(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a 16x8 image: top half bright red, bottom half bright blue.
	// Using 8x8 blocks avoids JPEG chroma subsampling bleed across the boundary.
	src := image.NewNRGBA(image.Rect(0, 0, 16, 8))
	for y := range 8 {
		for x := range 16 {
			if x < 8 {
				src.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255}) // Left half: Red
			} else {
				src.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255}) // Right half: Blue
			}
		}
	}

	t.Run("rotates 90 CW when EXIF Orientation is 6", func(t *testing.T) {
		p := filepath.Join(tmpDir, "rotated6.jpg")
		writeJPEGWithOrientation(t, p, src, 6)

		got, err := loadAndOrientImage(p)
		if err != nil {
			t.Fatalf("loadAndOrientImage failed: %v", err)
		}

		// 16x8 rotated 90 CW becomes 8x16, with left-half (Red) on top and right-half (Blue) on bottom
		if got.Bounds().Dx() != 8 || got.Bounds().Dy() != 16 {
			t.Fatalf("got dimensions %dx%d, want 8x16", got.Bounds().Dx(), got.Bounds().Dy())
		}

		topPixel := color.NRGBAModel.Convert(got.At(4, 2)).(color.NRGBA)
		if topPixel.R < 200 || topPixel.B > 50 {
			t.Errorf("expected top half to be red after rotation, got %+v", topPixel)
		}

		bottomPixel := color.NRGBAModel.Convert(got.At(4, 13)).(color.NRGBA)
		if bottomPixel.B < 200 || bottomPixel.R > 50 {
			t.Errorf("expected bottom half to be blue after rotation, got %+v", bottomPixel)
		}
	})

	t.Run("preserves dimensions when EXIF Orientation is 1", func(t *testing.T) {
		p := filepath.Join(tmpDir, "normal1.jpg")
		writeJPEGWithOrientation(t, p, src, 1)

		got, err := loadAndOrientImage(p)
		if err != nil {
			t.Fatalf("loadAndOrientImage failed: %v", err)
		}

		if got.Bounds().Dx() != 16 || got.Bounds().Dy() != 8 {
			t.Fatalf("got dimensions %dx%d, want 16x8", got.Bounds().Dx(), got.Bounds().Dy())
		}
	})

	t.Run("returns error on missing file", func(t *testing.T) {
		if _, err := loadAndOrientImage(filepath.Join(tmpDir, "does-not-exist.jpg")); err == nil {
			t.Fatalf("expected error for missing file, got nil")
		}
	})
}

func TestWriteVariant(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a 1200x600 (2:1) gradient source image
	src := image.NewNRGBA(image.Rect(0, 0, 1200, 600))
	for y := range 600 {
		for x := range 1200 {
			src.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x * 255) / 1200),
				G: uint8((y * 255) / 600),
				B: 128,
				A: 255,
			})
		}
	}

	t.Run("downscales to target width preserving aspect ratio", func(t *testing.T) {
		v := variant{name: "medium", width: 800, quality: 75}
		if err := writeVariant(src, tmpDir, "tarana-nsw", v); err != nil {
			t.Fatalf("writeVariant failed: %v", err)
		}

		outPath := filepath.Join(tmpDir, "medium", "tarana-nsw.webp")
		f, err := os.Open(outPath)
		if err != nil {
			t.Fatalf("failed to open output WebP: %v", err)
		}
		defer func() {
			err := f.Close()
			if err != nil {
				fmt.Println("error closing", outPath, err)
			}
		}()

		decoded, err := xwebp.Decode(f)
		if err != nil {
			t.Fatalf("failed to decode output WebP: %v", err)
		}

		if decoded.Bounds().Dx() != 800 || decoded.Bounds().Dy() != 400 {
			t.Errorf("decoded WebP dimensions = %dx%d, want 800x400",
				decoded.Bounds().Dx(), decoded.Bounds().Dy())
		}
	})

	t.Run("does not upscale narrower source image", func(t *testing.T) {
		v := variant{name: "large", width: 1600, quality: 75}
		if err := writeVariant(src, tmpDir, "tarana-nsw", v); err != nil {
			t.Fatalf("writeVariant failed: %v", err)
		}

		outPath := filepath.Join(tmpDir, "large", "tarana-nsw.webp")
		f, err := os.Open(outPath)
		if err != nil {
			t.Fatalf("failed to open output WebP: %v", err)
		}
		defer func() {
			err := f.Close()
			if err != nil {
				fmt.Println("error closing", outPath, err)
			}
		}()

		decoded, err := xwebp.Decode(f)
		if err != nil {
			t.Fatalf("failed to decode output WebP: %v", err)
		}
		if decoded.Bounds().Dx() != 1200 || decoded.Bounds().Dy() != 600 {
			t.Errorf("decoded WebP dimensions = %dx%d, want 1200x600 (no upscale)",
				decoded.Bounds().Dx(), decoded.Bounds().Dy())
		}
	})
}
