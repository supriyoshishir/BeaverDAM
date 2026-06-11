// Package imaging defines image thumbnailing and conversion behind an interface
// so the heavy libvips (cgo) dependency is optional.
//
// Build selection:
//   - default build: pure-Go implementation (image/draw + stdlib encoders).
//     Outputs PNG. No native dependencies; used for tests and lightweight dev.
//   - `-tags vips`:  govips/libvips implementation. Outputs WebP/AVIF and is the
//     production code path.
package imaging

import "context"

// Preset describes a thumbnail size. Height 0 means "derive from width,
// preserving aspect ratio". Crop true means cover-and-center-crop to WxH.
type Preset struct {
	Name   string
	Width  int
	Height int
	Crop   bool
}

// DefaultPresets are the three presets the upload pipeline generates.
var DefaultPresets = []Preset{
	{Name: "small", Width: 150, Height: 150, Crop: true},
	{Name: "medium", Width: 600, Height: 0, Crop: false},
	{Name: "large", Width: 1200, Height: 0, Crop: false},
}

// Result is an encoded image plus its final dimensions and container format.
type Result struct {
	Data   []byte
	Format string // "webp" | "png" | "jpeg" | "avif"
	Width  int
	Height int
}

// Processor generates thumbnails and converts images between formats.
type Processor interface {
	Thumbnail(ctx context.Context, src []byte, p Preset) (*Result, error)
	Convert(ctx context.Context, src []byte, format string, width int) (*Result, error)
}
