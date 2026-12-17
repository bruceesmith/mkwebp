package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kolesa-team/go-webp/v2/encoder"
	"github.com/kolesa-team/go-webp/v2/webp"
	"github.com/rwcarlsen/goexif/exif"
	"golang.org/x/image/draw"
)

type variant struct {
	name    string
	width   int
	quality float32
}

var defaultTiers = []variant{
	{name: "thumb", width: 400, quality: 75},
	{name: "medium", width: 800, quality: 75},
	{name: "large", width: 1600, quality: 75},
}

var mobileHeroTiers = []variant{
	{name: "thumb", width: 400, quality: 75},
	{name: "medium", width: 800, quality: 75},
}

func main() {
	outDir := flag.String("out", "./media/webp", "base output directory")
	slugFlag := flag.String("slug", "", "output base filename (defaults to input filename without extension)")
	heroFlag := flag.Bool("hero", false, "generate both -desktop (21:9) and -mobile (4:5) hero sets")
	cropFlag := flag.String("crop", "", "optional target aspect ratio as W:H (ignored when -hero is set)")
	focalFlag := flag.String("focal", "0.5,0.5", "focal point for cropping as X,Y in [0.0..1.0] (e.g. '0.5,0.35')")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Fatalf("usage: mkwebp [-out dir] [-slug name] [-hero] [-crop W:H] [-focal X,Y] <input-image>")
	}

	inputPath := flag.Arg(0)
	slug := *slugFlag
	if slug == "" {
		base := filepath.Base(inputPath)
		slug = strings.TrimSuffix(base, filepath.Ext(base))
	}

	fx, fy, err := parseFocal(*focalFlag)
	if err != nil {
		log.Fatalf("invalid -focal flag: %v", err)
	}

	srcImg, err := loadAndOrientImage(inputPath)
	if err != nil {
		log.Fatalf("failed to load %s: %v", inputPath, err)
	}

	if *heroFlag {
		desktopImg := cropToAspect(srcImg, 21.0/9.0, fx, fy)
		for _, t := range defaultTiers {
			if err := writeVariant(desktopImg, *outDir, slug+"-desktop", t); err != nil {
				log.Fatalf("failed to write desktop %s variant: %v", t.name, err)
			}
		}

		mobileImg := cropToAspect(srcImg, 4.0/5.0, fx, fy)
		for _, t := range mobileHeroTiers {
			if err := writeVariant(mobileImg, *outDir, slug+"-mobile", t); err != nil {
				log.Fatalf("failed to write mobile %s variant: %v", t.name, err)
			}
		}
		return
	}

	if *cropFlag != "" {
		targetRatio, err := parseRatio(*cropFlag)
		if err != nil {
			log.Fatalf("invalid -crop flag: %v", err)
		}
		srcImg = cropToAspect(srcImg, targetRatio, fx, fy)
	}

	for _, t := range defaultTiers {
		if err := writeVariant(srcImg, *outDir, slug, t); err != nil {
			log.Fatalf("failed to write %s variant: %v", t.name, err)
		}
	}
}

func loadAndOrientImage(path string) (image.Image, error) {
	dir := filepath.Dir(path)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	f, err := root.Open(filepath.Base(path))
	if err != nil {
		return nil, err
	}
	defer func() {
		err := f.Close()
		if err != nil {
			fmt.Printf("error closing image %s: %v\n", path, err)
		}
	}()

	orientation := 1
	if x, err := exif.Decode(f); err == nil {
		if tag, err := x.Get(exif.Orientation); err == nil {
			if val, err := tag.Int(0); err == nil {
				orientation = val
			}
		}
	}

	if _, err := f.Seek(0, 0); err != nil {
		return nil, err
	}

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	return applyOrientation(img, orientation), nil
}

func applyOrientation(src image.Image, orientation int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	switch orientation {
	case 2:
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				dst.Set(w-1-x, y, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	case 3:
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				dst.Set(w-1-x, h-1-y, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	case 4:
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				dst.Set(x, h-1-y, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	case 5:
		dst := image.NewNRGBA(image.Rect(0, 0, h, w))
		for y := range h {
			for x := range w {
				dst.Set(y, x, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	case 6:
		dst := image.NewNRGBA(image.Rect(0, 0, h, w))
		for y := range h {
			for x := range w {
				dst.Set(h-1-y, x, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	case 7:
		dst := image.NewNRGBA(image.Rect(0, 0, h, w))
		for y := range h {
			for x := range w {
				dst.Set(h-1-y, w-1-x, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	case 8:
		dst := image.NewNRGBA(image.Rect(0, 0, h, w))
		for y := range h {
			for x := range w {
				dst.Set(y, w-1-x, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	default:
		return src
	}
}

func parseRatio(s string) (float64, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("expected W:H format, got %q", s)
	}
	w, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil || w <= 0 {
		return 0, fmt.Errorf("invalid width in ratio %q", s)
	}
	h, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil || h <= 0 {
		return 0, fmt.Errorf("invalid height in ratio %q", s)
	}
	return w / h, nil
}

func parseFocal(s string) (float64, float64, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected X,Y format, got %q", s)
	}
	x, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil || x < 0 || x > 1 {
		return 0, 0, fmt.Errorf("focal X must be between 0.0 and 1.0")
	}
	y, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil || y < 0 || y > 1 {
		return 0, 0, fmt.Errorf("focal Y must be between 0.0 and 1.0")
	}
	return x, y, nil
}

func cropToAspect(src image.Image, targetRatio, fx, fy float64) image.Image {
	b := src.Bounds()
	srcW := float64(b.Dx())
	srcH := float64(b.Dy())
	srcRatio := srcW / srcH

	if math.Abs(srcRatio-targetRatio) < 1e-4 {
		return src
	}

	cropW, cropH := srcW, srcH
	if srcRatio > targetRatio {
		cropW = srcH * targetRatio
	} else {
		cropH = srcW / targetRatio
	}

	cx := fx * srcW
	cy := fy * srcH
	minX := clamp(cx-cropW/2, 0, srcW-cropW)
	minY := clamp(cy-cropH/2, 0, srcH-cropH)

	rect := image.Rect(
		b.Min.X+int(math.Round(minX)),
		b.Min.Y+int(math.Round(minY)),
		b.Min.X+int(math.Round(minX+cropW)),
		b.Min.Y+int(math.Round(minY+cropH)),
	)

	if sub, ok := src.(interface {
		SubImage(r image.Rectangle) image.Image
	}); ok {
		return sub.SubImage(rect)
	}

	dst := image.NewNRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Copy(dst, image.Point{}, src, rect, draw.Src, nil)
	return dst
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func writeVariant(src image.Image, baseDir, slug string, v variant) error {
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	targetW := min(srcW, v.width)
	targetH := int(math.Round(float64(srcH) * (float64(targetW) / float64(srcW))))

	dst := image.NewNRGBA(image.Rect(0, 0, targetW, targetH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, srcBounds, draw.Over, nil)

	tierDir := filepath.Join(baseDir, v.name)
	if err := os.MkdirAll(tierDir, 0o750); err != nil {
		return err
	}

	root, err := os.OpenRoot(tierDir)
	if err != nil {
		return err
	}
	outPath := slug + ".webp"
	outFile, err := root.Create(outPath)
	if err != nil {
		return err
	}
	defer func() {
		err := outFile.Close()
		if err != nil {
			fmt.Printf("error closing image %s: %v\n", outPath, err)
		}
	}()
	opts, err := encoder.NewLossyEncoderOptions(encoder.PresetPhoto, v.quality)
	if err != nil {
		return err
	}

	if err := webp.Encode(outFile, dst, opts); err != nil {
		return err
	}

	info, _ := outFile.Stat()
	fmt.Printf("wrote %s (%dx%d, %.1f KB)\n", outPath, targetW, targetH, float64(info.Size())/1024.0)
	return nil
}
