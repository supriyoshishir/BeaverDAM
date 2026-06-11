// Package ai defines the vision/AI analysis interface and result types.
package ai

import "context"

// VisionService analyzes an image and returns tags, captions, and safety signals.
type VisionService interface {
	AnalyzeImage(ctx context.Context, imageURL string) (*ImageAnalysis, error)
}

// ImageAnalysis is the normalized result of an image analysis.
type ImageAnalysis struct {
	Tags       []TagResult `json:"tags"`
	Caption    string      `json:"caption"`
	Categories []string    `json:"categories"`
	Colors     ColorInfo   `json:"colors"`
	Adult      AdultInfo   `json:"adult"`
}

// TagResult is a single tag with a model confidence score in [0,1].
type TagResult struct {
	Name       string  `json:"name"`
	Confidence float64 `json:"confidence"`
}

// ColorInfo describes the dominant colors of an image.
type ColorInfo struct {
	Dominant        []string `json:"dominant"`
	Accent          string   `json:"accent"`
	IsBlackAndWhite bool     `json:"is_black_and_white"`
}

// AdultInfo holds content-safety scores.
type AdultInfo struct {
	IsAdult    bool    `json:"is_adult"`
	IsRacy     bool    `json:"is_racy"`
	AdultScore float64 `json:"adult_score"`
	RacyScore  float64 `json:"racy_score"`
}
