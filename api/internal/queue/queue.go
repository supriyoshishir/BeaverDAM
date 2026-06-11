// Package queue defines the message queue interface, topics, and payload types.
package queue

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

// Handler processes a single message. Returning an error triggers a retry; after
// the backend's max delivery attempts the message is dead-lettered.
type Handler func(ctx context.Context, msg []byte) error

// Queue is the interface all message queue backends must satisfy.
type Queue interface {
	// Publish sends a raw message to a topic.
	Publish(ctx context.Context, topic string, message []byte) error

	// Subscribe registers a handler for a topic. It returns once the subscription
	// is established; messages are delivered to the handler on background goroutines
	// until ctx is cancelled.
	Subscribe(ctx context.Context, topic string, handler Handler) error
}

// ── Topics ──────────────────────────────────────────────────────────────────

const (
	TopicAssetUploaded         = "asset.uploaded"
	TopicAssetTranscode        = "asset.transcode"
	TopicWorkflowStepCompleted = "workflow.step_completed"
	// TopicAssetScanResult carries malware-scan verdicts. In production these
	// originate from Defender for Storage via an Event Grid subscription routed to
	// the Service Bus topic of the same name.
	TopicAssetScanResult = "asset.scan_result"
)

// maxDeliveryAttempts is the number of times a message is retried before being
// moved to the dead-letter queue.
const MaxDeliveryAttempts = 3

// ── Payloads ──────────────────────────────────────────────────────────────────

// AssetUploadedPayload is published when an upload is confirmed.
type AssetUploadedPayload struct {
	TenantID uuid.UUID `json:"tenant_id"`
	AssetID  uuid.UUID `json:"asset_id"`
	BlobPath string    `json:"blob_path"`
	MimeType string    `json:"mime_type"`
}

// AssetTranscodePayload requests a format/resolution conversion.
type AssetTranscodePayload struct {
	TenantID     uuid.UUID `json:"tenant_id"`
	AssetID      uuid.UUID `json:"asset_id"`
	SourceBlob   string    `json:"source_blob"`
	TargetFormat string    `json:"target_format"` // "jpeg" | "png" | "webp" | "avif"
	TargetWidth  int       `json:"target_width"`  // 0 = keep original width
}

// AssetScanResultPayload is the worker's normalized malware-scan verdict. The
// production source is a Defender for Storage Event Grid event (parsed by the
// worker); this struct is also used directly by tests and the memory queue.
type AssetScanResultPayload struct {
	TenantID uuid.UUID `json:"tenant_id"`
	AssetID  uuid.UUID `json:"asset_id"`
	Verdict  string    `json:"verdict"` // "clean" | "malicious"
	Detail   string    `json:"detail"`
}

// WorkflowStepCompletedPayload signals that a workflow action was taken.
type WorkflowStepCompletedPayload struct {
	TenantID   uuid.UUID `json:"tenant_id"`
	InstanceID uuid.UUID `json:"instance_id"`
	StepIndex  int       `json:"step_index"`
}

// Marshal is a convenience wrapper for json.Marshal used by publishers.
func Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
