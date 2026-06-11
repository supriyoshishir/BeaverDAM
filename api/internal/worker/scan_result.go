package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/queue"
)

// eventGridEvent is the minimal Event Grid envelope for a Defender for Storage
// malware-scanning result (eventType Microsoft.Security.MalwareScanningResult).
type eventGridEvent struct {
	EventType string `json:"eventType"`
	Data      struct {
		BlobURI        string `json:"blobUri"`
		ScanResultType string `json:"scanResultType"` // "Malicious" | "No threats found"
	} `json:"data"`
}

const defenderEventType = "Microsoft.Security.MalwareScanningResult"

// HandleScanResult processes an async malware-scan verdict. It accepts either a
// Defender for Storage Event Grid event (production, routed via Event Grid →
// Service Bus) or the normalized queue.AssetScanResultPayload (tests/dev).
//
// Malicious assets are quarantined: status set to quarantined, the blob deleted,
// and an audit-log entry written. Clean assets in the "scanning" state are
// promoted to "clean" and re-indexed for search.
func (p *Pipeline) HandleScanResult(ctx context.Context, msg []byte) error {
	tenantID, assetID, verdict, detail, err := parseScanResult(msg)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("scan_result: bad payload")
		return nil // unparseable — drop, don't retry forever
	}

	logger := zerolog.Ctx(ctx).With().
		Str("tenant_id", tenantID.String()).
		Str("asset_id", assetID.String()).
		Str("verdict", verdict).
		Logger()
	ctx = logger.WithContext(ctx)

	if p.health != nil {
		defer p.health.MarkProcessed()
	}

	asset, err := p.loadAsset(ctx, tenantID, assetID)
	if err != nil {
		return err // retryable
	}
	if asset == nil {
		logger.Warn().Msg("scan_result: asset gone; dropping")
		return nil
	}

	switch verdict {
	case "malicious":
		return p.quarantine(ctx, asset, detail)
	case "clean":
		if asset.Status == domain.AssetStatusScanning {
			asset.Status = domain.AssetStatusClean
			setMetadata(asset, "scan", map[string]any{"verdict": "clean"})
			if err := p.persist(ctx, tenantID, asset); err != nil {
				return err
			}
			if err := p.search.IndexAsset(ctx, tenantID, asset); err != nil {
				logger.Warn().Err(err).Msg("scan_result: reindex after clean failed")
			}
		}
		logger.Info().Msg("scan_result: asset cleared")
		return nil
	default:
		logger.Warn().Msg("scan_result: unknown verdict; ignoring")
		return nil
	}
}

// quarantine removes a malicious asset from circulation: status → quarantined,
// blob deleted, audit logged. The DB write is the source of truth; a failed blob
// delete is logged but does not fail the message (the asset is already blocked).
func (p *Pipeline) quarantine(ctx context.Context, asset *domain.Asset, detail string) error {
	logger := zerolog.Ctx(ctx)
	asset.Status = domain.AssetStatusQuarantined
	setMetadata(asset, "scan", map[string]any{"verdict": "malicious", "detail": detail})

	err := p.db.WithTenant(ctx, asset.TenantID, func(tx pgx.Tx) error {
		if err := p.assetRepo.Update(ctx, tx, asset); err != nil {
			return err
		}
		return p.assetRepo.InsertAuditLog(ctx, tx, &domain.AuditLog{
			ID:           uuid.New(),
			TenantID:     asset.TenantID,
			UserID:       nil, // system action
			Action:       "asset.quarantined",
			ResourceType: "asset",
			ResourceID:   &asset.ID,
			Details:      json.RawMessage(fmt.Sprintf(`{"detail":%q}`, detail)),
		})
	})
	if err != nil {
		return err // retryable
	}

	if err := p.storage.DeleteBlob(ctx, asset.TenantID, asset.BlobPath); err != nil {
		logger.Warn().Err(err).Msg("scan_result: delete quarantined blob failed")
	}
	logger.Warn().Str("detail", detail).Msg("asset quarantined by malware scan")
	return nil
}

// parseScanResult normalizes either an Event Grid Defender event or the native
// payload into (tenant, asset, verdict, detail).
func parseScanResult(msg []byte) (tenantID, assetID uuid.UUID, verdict, detail string, err error) {
	// Try the Event Grid / Defender shape first.
	var eg eventGridEvent
	if json.Unmarshal(msg, &eg) == nil && eg.EventType == defenderEventType && eg.Data.BlobURI != "" {
		t, a, perr := tenantAssetFromBlobURI(eg.Data.BlobURI)
		if perr != nil {
			return tenantID, assetID, "", "", perr
		}
		v := "clean"
		if strings.EqualFold(eg.Data.ScanResultType, "Malicious") {
			v = "malicious"
		}
		return t, a, v, eg.Data.ScanResultType, nil
	}

	// Fall back to the normalized native payload.
	var np queue.AssetScanResultPayload
	if json.Unmarshal(msg, &np) == nil && np.AssetID != uuid.Nil {
		return np.TenantID, np.AssetID, strings.ToLower(np.Verdict), np.Detail, nil
	}
	return tenantID, assetID, "", "", fmt.Errorf("unrecognized scan-result message")
}

// tenantAssetFromBlobURI extracts the tenant and asset IDs from a blob URL whose
// path follows the convention /{container}/{tenantID}/{assetID}/v{n}/{filename}.
func tenantAssetFromBlobURI(blobURI string) (uuid.UUID, uuid.UUID, error) {
	u, err := url.Parse(blobURI)
	if err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("parse blob uri: %w", err)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	// parts: [container, tenantID, assetID, vN, filename...]
	if len(parts) < 3 {
		return uuid.Nil, uuid.Nil, fmt.Errorf("unexpected blob path %q", u.Path)
	}
	tenantID, err := uuid.Parse(parts[1])
	if err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("parse tenant id: %w", err)
	}
	assetID, err := uuid.Parse(parts[2])
	if err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("parse asset id: %w", err)
	}
	return tenantID, assetID, nil
}
