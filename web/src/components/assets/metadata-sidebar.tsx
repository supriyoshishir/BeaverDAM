"use client";

import { AssetStatusBadge } from "@/components/assets/asset-status-badge";
import { TagEditor } from "@/components/assets/tag-editor";
import { categoryLabel } from "@/components/assets/file-type-icon";
import { formatBytes, formatRelativeTime } from "@/lib/format";
import type { Asset } from "@/types";

function formatDuration(seconds: number): string {
  const m = Math.floor(seconds / 60);
  const s = Math.round(seconds % 60);
  return `${m}:${s.toString().padStart(2, "0")}`;
}

function Field({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex justify-between gap-4 py-1.5 text-sm">
      <span className="text-muted-foreground">{label}</span>
      <span className="text-right font-medium">{value}</span>
    </div>
  );
}

export function MetadataSidebar({
  asset,
  canEdit,
}: {
  asset: Asset;
  canEdit: boolean;
}) {
  // Custom metadata: surface only flat string/number entries (the processing
  // pipeline also stores nested objects we skip here).
  const customEntries = Object.entries(asset.metadata).filter(
    ([, v]) => typeof v === "string" || typeof v === "number",
  );

  return (
    <aside className="flex w-full flex-col gap-5 lg:w-80 lg:shrink-0">
      <div>
        {/* Renaming requires a backend update endpoint (PATCH /assets/{id}),
            which does not exist yet — shown read-only for now. */}
        <h2 className="break-words font-heading text-base font-semibold">
          {asset.filename}
        </h2>
        <div className="mt-1">
          <AssetStatusBadge status={asset.status} />
        </div>
      </div>

      <section>
        <h3 className="mb-1 text-xs font-semibold uppercase text-muted-foreground">
          File info
        </h3>
        <div className="divide-y divide-border">
          <Field label="Type" value={categoryLabel(asset.mimeType)} />
          <Field label="Size" value={formatBytes(asset.fileSizeBytes)} />
          {asset.width && asset.height && (
            <Field label="Dimensions" value={`${asset.width} × ${asset.height}`} />
          )}
          {asset.durationSeconds != null && (
            <Field label="Duration" value={formatDuration(asset.durationSeconds)} />
          )}
          <Field label="Version" value={`v${asset.currentVersion}`} />
        </div>
      </section>

      <section>
        <h3 className="mb-2 text-xs font-semibold uppercase text-muted-foreground">
          Tags
        </h3>
        <TagEditor asset={asset} canEdit={canEdit} />
      </section>

      {customEntries.length > 0 && (
        <section>
          <h3 className="mb-1 text-xs font-semibold uppercase text-muted-foreground">
            Metadata
          </h3>
          <div className="divide-y divide-border">
            {customEntries.map(([k, v]) => (
              <Field key={k} label={k} value={String(v)} />
            ))}
          </div>
        </section>
      )}

      <section>
        <h3 className="mb-1 text-xs font-semibold uppercase text-muted-foreground">
          Details
        </h3>
        <div className="divide-y divide-border">
          <Field label="Uploaded by" value={`User ${asset.uploadedBy.slice(0, 6)}`} />
          <Field label="Uploaded" value={formatRelativeTime(asset.createdAt)} />
        </div>
      </section>
    </aside>
  );
}
