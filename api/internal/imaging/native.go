//go:build !vips

package imaging

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// NativeProcessor is the pure-Go default. It resizes with a high-quality kernel
// and encodes PNG (or JPEG when requested). It never upscales beyond the source.
//
// NOTE: it cannot emit real WebP/AVIF — those require the `vips` build tag.
// Thumbnails are therefore PNG in the default build; the pipeline reads the
// Result.Format to choose the blob extension accordingly.
type NativeProcessor struct{}

// NewProcessor returns the pure-Go processor (default build).
func NewProcessor() (Processor, error) { return &NativeProcessor{}, nil }

func (p *NativeProcessor) Thumbnail(_ context.Context, src []byte, preset Preset) (*Result, error) {
	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	var dst image.Image
	if preset.Crop && preset.Height > 0 {
		dst = coverCrop(img, preset.Width, preset.Height)
	} else {
		dst = fitWidth(img, preset.Width)
	}
	return encodePNG(dst)
}

func (p *NativeProcessor) Convert(_ context.Context, src []byte, format string, width int) (*Result, error) {
	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	if width > 0 {
		img = fitWidth(img, width)
	}
	switch format {
	case "jpeg", "jpg":
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
			return nil, err
		}
		b := img.Bounds()
		return &Result{Data: buf.Bytes(), Format: "jpeg", Width: b.Dx(), Height: b.Dy()}, nil
	case "png", "webp", "avif", "":
		// Pure-Go build can only emit PNG; webp/avif degrade to PNG bytes.
		return encodePNG(img)
	default:
		return nil, fmt.Errorf("unsupported target format %q in native build", format)
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

// fitWidth scales the image to targetW preserving aspect ratio, never upscaling.
func fitWidth(img image.Image, targetW int) image.Image {
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if targetW <= 0 || targetW >= srcW {
		return img // no upscaling
	}
	targetH := srcH * targetW / srcW
	if targetH < 1 {
		targetH = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	return dst
}

// coverCrop scales to cover WxH then center-crops, never upscaling past source.
func coverCrop(img image.Image, w, h int) image.Image {
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if w > srcW {
		w = srcW
	}
	if h > srcH {
		h = srcH
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}

	// Scale factor to cover the target box.
	scaleW := float64(w) / float64(srcW)
	scaleH := float64(h) / float64(srcH)
	scale := scaleW
	if scaleH > scale {
		scale = scaleH
	}
	scaledW := int(float64(srcW) * scale)
	scaledH := int(float64(srcH) * scale)
	if scaledW < w {
		scaledW = w
	}
	if scaledH < h {
		scaledH = h
	}

	scaled := image.NewRGBA(image.Rect(0, 0, scaledW, scaledH))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), img, b, xdraw.Over, nil)

	// Center crop.
	offX := (scaledW - w) / 2
	offY := (scaledH - h) / 2
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.Draw(dst, dst.Bounds(), scaled, image.Pt(offX, offY), xdraw.Src)
	return dst
}

func encodePNG(img image.Image) (*Result, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	b := img.Bounds()
	return &Result{Data: buf.Bytes(), Format: "png", Width: b.Dx(), Height: b.Dy()}, nil
}
