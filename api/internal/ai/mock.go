package ai

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
)

// MockVision returns deterministic results derived from the image URL, so the
// same input always yields the same analysis (useful for idempotency tests).
type MockVision struct{}

func NewMock() *MockVision { return &MockVision{} }

var mockTagPool = []string{
	"nature", "people", "architecture", "food", "technology",
	"abstract", "landscape", "portrait", "indoor", "outdoor",
}

func (m *MockVision) AnalyzeImage(_ context.Context, imageURL string) (*ImageAnalysis, error) {
	sum := sha256.Sum256([]byte(imageURL))
	seed := binary.BigEndian.Uint64(sum[:8])

	// Pick three stable tags from the pool based on the hash.
	tags := make([]TagResult, 0, 3)
	for i := 0; i < 3; i++ {
		idx := int((seed >> (i * 8)) % uint64(len(mockTagPool)))
		conf := 0.70 + float64((seed>>(i*4))%30)/100.0 // 0.70–0.99
		tags = append(tags, TagResult{Name: mockTagPool[idx], Confidence: conf})
	}

	return &ImageAnalysis{
		Tags:       tags,
		Caption:    "A sample image analyzed by the mock vision service.",
		Categories: []string{"others_"},
		Colors: ColorInfo{
			Dominant:        []string{"White", "Black"},
			Accent:          "0078D4",
			IsBlackAndWhite: false,
		},
		Adult: AdultInfo{IsAdult: false, IsRacy: false, AdultScore: 0.01, RacyScore: 0.02},
	}, nil
}
