package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// AzureVision calls the Azure AI Vision 4.0 Image Analysis REST API.
//
// Endpoint example: https://<resource>.cognitiveservices.azure.com
// Auth: Ocp-Apim-Subscription-Key header.
type AzureVision struct {
	endpoint string
	apiKey   string
	client   *http.Client
}

func NewAzureVision(endpoint, apiKey string) *AzureVision {
	return &AzureVision{
		endpoint: strings.TrimRight(endpoint, "/"),
		apiKey:   apiKey,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

// azureAnalyzeResponse maps the subset of the Vision 4.0 response we consume.
type azureAnalyzeResponse struct {
	CaptionResult *struct {
		Text       string  `json:"text"`
		Confidence float64 `json:"confidence"`
	} `json:"captionResult"`
	TagsResult *struct {
		Values []struct {
			Name       string  `json:"name"`
			Confidence float64 `json:"confidence"`
		} `json:"values"`
	} `json:"tagsResult"`
}

func (a *AzureVision) AnalyzeImage(ctx context.Context, imageURL string) (*ImageAnalysis, error) {
	// Request caption + tags features against an image URL.
	url := fmt.Sprintf(
		"%s/computervision/imageanalysis:analyze?api-version=2023-10-01&features=caption,tags",
		a.endpoint,
	)
	body, _ := json.Marshal(map[string]string{"url": imageURL})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Ocp-Apim-Subscription-Key", a.apiKey)

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("azure vision request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("azure vision returned status %d", resp.StatusCode)
	}

	var raw azureAnalyzeResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode azure vision response: %w", err)
	}

	out := &ImageAnalysis{}
	if raw.CaptionResult != nil {
		out.Caption = raw.CaptionResult.Text
	}
	if raw.TagsResult != nil {
		for _, t := range raw.TagsResult.Values {
			out.Tags = append(out.Tags, TagResult{Name: t.Name, Confidence: t.Confidence})
		}
	}
	return out, nil
}
