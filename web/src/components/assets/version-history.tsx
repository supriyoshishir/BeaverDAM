"use client";

import * as React from "react";
import { useQueryClient } from "@tanstack/react-query";
import { History, Loader2, RotateCcw, Upload } from "lucide-react";

import { Button } from "@/components/ui/button";
import { api } from "@/lib/api";
import { contentTypeFor, validateFile } from "@/lib/file-types";
import { formatBytes, formatRelativeTime } from "@/lib/format";
import { useAssetVersions, useRestoreVersion } from "@/hooks/use-asset";
import type { Asset } from "@/types";

interface VersionUploadResponse {
  asset_id: string;
  upload_url: string;
  blob_path: string;
}

export function VersionHistory({
  asset,
  canEdit,
}: {
  asset: Asset;
  canEdit: boolean;
}) {
  const qc = useQueryClient();
  const versions = useAssetVersions(asset.id);
  const restore = useRestoreVersion(asset.id);

  const fileInput = React.useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);

  async function uploadNewVersion(file: File) {
    setError(null);
    const v = validateFile(file);
    if (!v.ok) {
      setError(v.error ?? "Invalid file");
      return;
    }
    setUploading(true);
    try {
      // 1. Request a SAS URL for the next version.
      const sas = await api.post<VersionUploadResponse>(
        `/api/v1/assets/${asset.id}/versions`,
        {
          filename: file.name,
          content_type: contentTypeFor(file),
          file_size_bytes: file.size,
        },
      );
      // 2. PUT to blob storage.
      const put = await fetch(sas.upload_url, {
        method: "PUT",
        headers: {
          "x-ms-blob-type": "BlockBlob",
          "Content-Type": contentTypeFor(file),
        },
        body: file,
      });
      if (!put.ok) throw new Error(`Storage upload failed (${put.status})`);
      // 3. Finalize the version.
      await api.post(`/api/v1/assets/${asset.id}/versions/confirm`, {
        blob_path: sas.blob_path,
        change_note: "",
      });
      await qc.invalidateQueries({ queryKey: ["asset", asset.id] });
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to upload new version",
      );
    } finally {
      setUploading(false);
    }
  }

  return (
    <div className="flex flex-col gap-4">
      {canEdit && (
        <div>
          <input
            ref={fileInput}
            type="file"
            hidden
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) void uploadNewVersion(f);
              e.target.value = "";
            }}
          />
          <Button
            variant="outline"
            size="sm"
            disabled={uploading}
            onClick={() => fileInput.current?.click()}
          >
            {uploading ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Upload className="size-4" />
            )}
            Upload new version
          </Button>
          {error && <p className="mt-2 text-xs text-destructive">{error}</p>}
        </div>
      )}

      {versions.isLoading ? (
        <div className="flex justify-center py-6">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      ) : !versions.data || versions.data.length === 0 ? (
        <div className="flex flex-col items-center gap-2 py-8 text-center text-sm text-muted-foreground">
          <History className="size-6" />
          No version history.
        </div>
      ) : (
        <ul className="flex flex-col divide-y divide-border rounded-lg border border-border">
          {versions.data.map((v) => {
            const isCurrent = v.versionNumber === asset.currentVersion;
            return (
              <li key={v.id} className="flex items-center gap-3 p-3">
                <div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium">
                  v{v.versionNumber}
                </div>
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium">
                    Version {v.versionNumber}
                    {isCurrent && (
                      <span className="ml-2 rounded bg-primary/10 px-1.5 py-0.5 text-[10px] text-primary">
                        current
                      </span>
                    )}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    {formatBytes(v.fileSizeBytes)} · {formatRelativeTime(v.createdAt)}
                    {v.changeNote ? ` · ${v.changeNote}` : ""}
                  </p>
                </div>
                {canEdit && !isCurrent && (
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={restore.isPending}
                    onClick={() => restore.mutate(v.versionNumber)}
                  >
                    <RotateCcw className="size-3.5" />
                    Restore
                  </Button>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
