//go:build vips

package imaging

import (
	"context"
	"fmt"
	"sync"

	"github.com/davidbyttow/govips/v2/vips"
)

var startupOnce sync.Once

// VipsProcessor is the libvips-backed production implementation. It emits real
// WebP thumbnails and supports JPEG/PNG/WebP/AVIF conversions.
type VipsProcessor struct{}

// NewProcessor initialises libvips (once) and returns the vips processor.
func NewProcessor() (Processor, error) {
	startupOnce.Do(func() { vips.Startup(nil) })
	return &VipsProcessor{}, nil
}

func (p *VipsProcessor) Thumbnail(_ context.Context, src []byte, preset Preset) (*Result, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, fmt.Errorf("vips load: %w", err)
	}
	defer img.Close()

	if preset.Crop && preset.Height > 0 {
		if err := img.Thumbnail(preset.Width, preset.Height, vips.InterestingCentre); err != nil {
			return nil, err
		}
	} else {
		// Fit to width, preserve aspect ratio (tall box, no crop).
		if err := img.Thumbnail(preset.Width, 1<<15, vips.InterestingNone); err != nil {
			return nil, err
		}
	}

	data, _, err := img.ExportWebp(&vips.WebpExportParams{Quality: 80})
	if err != nil {
		return nil, fmt.Errorf("vips export webp: %w", err)
	}
	return &Result{Data: data, Format: "webp", Width: img.Width(), Height: img.Height()}, nil
}

func (p *VipsProcessor) Convert(_ context.Context, src []byte, format string, width int) (*Result, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, fmt.Errorf("vips load: %w", err)
	}
	defer img.Close()

	if width > 0 && width < img.Width() {
		if err := img.Thumbnail(width, 1<<15, vips.InterestingNone); err != nil {
			return nil, err
		}
	}

	var (
		data []byte
		out  string
	)
	switch format {
	case "jpeg", "jpg":
		data, _, err = img.ExportJpeg(&vips.JpegExportParams{Quality: 85})
		out = "jpeg"
	case "png":
		data, _, err = img.ExportPng(&vips.PngExportParams{})
		out = "png"
	case "webp", "":
		data, _, err = img.ExportWebp(&vips.WebpExportParams{Quality: 80})
		out = "webp"
	case "avif":
		data, _, err = img.ExportAvif(&vips.AvifExportParams{Quality: 60})
		out = "avif"
	default:
		return nil, fmt.Errorf("unsupported target format %q", format)
	}
	if err != nil {
		return nil, fmt.Errorf("vips export %s: %w", format, err)
	}
	return &Result{Data: data, Format: out, Width: img.Width(), Height: img.Height()}, nil
}
