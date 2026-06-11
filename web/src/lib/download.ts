import { api } from "@/lib/api";

interface BulkDownloadResult {
  AssetIDs: string[];
  DownloadURLs: Record<string, string>;
}

/** Trigger a browser download for a URL without navigating away. */
export function triggerDownload(url: string, filename?: string): void {
  const a = document.createElement("a");
  a.href = url;
  if (filename) a.download = filename;
  a.rel = "noopener";
  a.target = "_blank";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

/**
 * Resolve short-lived download URLs for the given assets via the bulk-download
 * endpoint and trigger a download for each. (The backend returns per-asset URLs
 * immediately rather than a zip.)
 */
export async function downloadAssets(assetIds: string[]): Promise<void> {
  if (assetIds.length === 0) return;
  const res = await api.post<BulkDownloadResult>("/api/v1/assets/bulk/download", {
    asset_ids: assetIds,
  });
  const urls = res?.DownloadURLs ?? {};
  for (const id of assetIds) {
    const url = urls[id];
    if (url) triggerDownload(url);
  }
}
