package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/rs/zerolog"

	"github.com/beaverdam/beaverdam/internal/queue"
)

// HandleTranscode is the queue handler for the asset.transcode topic.
// v1 supports image format conversion/resize only (via the imaging Processor).
// Video transcoding (ffmpeg) is a future phase.
func (p *Pipeline) HandleTranscode(ctx context.Context, msg []byte) error {
	var payload queue.AssetTranscodePayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("asset.transcode: bad payload")
		return nil
	}

	logger := zerolog.Ctx(ctx).With().
		Str("tenant_id", payload.TenantID.String()).
		Str("asset_id", payload.AssetID.String()).
		Str("target_format", payload.TargetFormat).
		Logger()

	// Load source asset to confirm it's an image (v1 restriction).
	asset, err := p.loadAsset(ctx, payload.TenantID, payload.AssetID)
	if err != nil {
		return err
	}
	if asset == nil {
		logger.Warn().Msg("transcode: asset gone")
		return nil
	}
	if !isImage(asset.MimeType) {
		logger.Warn().Msg("transcode: only image conversion supported in v1")
		return nil
	}

	src := payload.SourceBlob
	if src == "" {
		src = asset.BlobPath
	}

	rc, _, err := p.storage.DownloadBlob(ctx, payload.TenantID, src)
	if err != nil {
		return err // retryable
	}
	raw, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		return err
	}

	res, err := p.imaging.Convert(ctx, raw, payload.TargetFormat, payload.TargetWidth)
	if err != nil {
		logger.Error().Err(err).Msg("transcode: conversion failed")
		return nil // content failure — don't retry forever
	}

	dst := fmt.Sprintf("%s/%s/derived/%s.%s",
		payload.TenantID, payload.AssetID, payload.TargetFormat, res.Format)
	if err := p.storage.UploadBlob(ctx, payload.TenantID, dst, res.Data, contentTypeFor(res.Format)); err != nil {
		return err // retryable
	}

	url, _ := p.storage.GenerateDownloadURL(ctx, payload.TenantID, dst, downloadURLTTL)
	logger.Info().Str("blob_path", dst).Str("url", url).Msg("transcode complete")

	if p.health != nil {
		p.health.MarkProcessed()
	}
	return nil
}

// HandleWorkflowStepCompleted is the queue handler for workflow.step_completed.
// Full workflow progression lands in Phase 6; v1 acknowledges and logs.
func (p *Pipeline) HandleWorkflowStepCompleted(ctx context.Context, msg []byte) error {
	var payload queue.WorkflowStepCompletedPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("workflow.step_completed: bad payload")
		return nil
	}
	zerolog.Ctx(ctx).Info().
		Str("tenant_id", payload.TenantID.String()).
		Str("instance_id", payload.InstanceID.String()).
		Int("step_index", payload.StepIndex).
		Msg("workflow.step_completed received (progression deferred to Phase 6)")

	if p.health != nil {
		p.health.MarkProcessed()
	}
	return nil
}
