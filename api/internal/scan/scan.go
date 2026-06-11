// Package scan defines the virus-scanning interface used by the upload pipeline.
package scan

import (
	"context"

	"github.com/google/uuid"
)

// Verdict is the outcome of a scan.
type Verdict string

const (
	VerdictClean      Verdict = "clean"
	VerdictMalicious  Verdict = "malicious"
	VerdictNotScanned Verdict = "not_scanned"
	// VerdictPending means scanning is performed asynchronously (Defender for
	// Storage) and the result will arrive later via the scan-result topic. The
	// pipeline should continue but leave the asset in the "scanning" state.
	VerdictPending Verdict = "pending"
)

// Result is a scan outcome with an optional human-readable detail.
type Result struct {
	Verdict Verdict
	Detail  string
}

// Scanner checks a stored blob for malware.
type Scanner interface {
	Scan(ctx context.Context, tenantID uuid.UUID, blobPath string) (*Result, error)
}

// AllowAll is the local-dev scanner: everything is clean.
type AllowAll struct{}

func NewAllowAll() *AllowAll { return &AllowAll{} }

func (a *AllowAll) Scan(_ context.Context, _ uuid.UUID, _ string) (*Result, error) {
	return &Result{Verdict: VerdictClean}, nil
}

// Deferred is the production scanner used with Microsoft Defender for Storage.
// Defender scans every uploaded blob asynchronously and emits the verdict via
// Event Grid, which is routed to the worker's scan-result topic. So the inline
// scan step does not block: it returns VerdictPending and the asset stays in the
// "scanning" state until the async result arrives (see worker.HandleScanResult).
type Deferred struct{}

func NewDeferred() *Deferred { return &Deferred{} }

func (d *Deferred) Scan(_ context.Context, _ uuid.UUID, _ string) (*Result, error) {
	return &Result{Verdict: VerdictPending, Detail: "awaiting Defender for Storage scan"}, nil
}
