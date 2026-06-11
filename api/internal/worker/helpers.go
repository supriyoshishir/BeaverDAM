package worker

import (
	"bytes"
	"encoding/json"
	"path"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"

	"github.com/beaverdam/beaverdam/internal/domain"
)

const downloadURLTTL = time.Hour

// setMetadata merges key=value into the asset's metadata JSONB document.
func setMetadata(asset *domain.Asset, key string, value any) {
	doc := map[string]any{}
	if len(asset.Metadata) > 0 {
		_ = json.Unmarshal(asset.Metadata, &doc)
	}
	doc[key] = value
	if b, err := json.Marshal(doc); err == nil {
		asset.Metadata = b
	}
}

func isImage(mimeType string) bool {
	return strings.HasPrefix(mimeType, "image/")
}

// baseName strips directory and extension, returning a clean stem for thumb names.
func baseName(filename string) string {
	b := path.Base(filename)
	if ext := path.Ext(b); ext != "" {
		b = strings.TrimSuffix(b, ext)
	}
	if b == "" {
		return "file"
	}
	return b
}

func contentTypeFor(format string) string {
	switch format {
	case "webp":
		return "image/webp"
	case "png":
		return "image/png"
	case "jpeg", "jpg":
		return "image/jpeg"
	case "avif":
		return "image/avif"
	default:
		return "application/octet-stream"
	}
}

// extractEXIF pulls a small, stable set of EXIF fields. Returns nil if absent.
func extractEXIF(raw []byte) map[string]string {
	x, err := exif.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	out := map[string]string{}
	fields := []exif.FieldName{
		exif.Make, exif.Model, exif.DateTimeOriginal,
		exif.LensModel, exif.FocalLength, exif.FNumber,
		exif.ExposureTime, exif.ISOSpeedRatings, exif.Orientation,
	}
	for _, f := range fields {
		if tag, err := x.Get(f); err == nil && tag != nil {
			out[string(f)] = strings.Trim(tag.String(), "\"")
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parseAIEnabled inspects tenant settings; AI tagging defaults to enabled unless
// explicitly disabled via {"ai_tagging": false} or {"features":{"ai_tagging": false}}.
func parseAIEnabled(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return true
	}
	var s struct {
		AITagging *bool `json:"ai_tagging"`
		Features  struct {
			AITagging *bool `json:"ai_tagging"`
		} `json:"features"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return true
	}
	if s.AITagging != nil {
		return *s.AITagging
	}
	if s.Features.AITagging != nil {
		return *s.Features.AITagging
	}
	return true
}
