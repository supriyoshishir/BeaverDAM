"use client";

import { useRouter } from "next/navigation";

import { cn } from "@/lib/utils";
import { Checkbox } from "@/components/ui/checkbox";
import { Skeleton } from "@/components/ui/skeleton";
import { FileTypeIcon, categoryLabel } from "@/components/assets/file-type-icon";
import { AssetStatusBadge } from "@/components/assets/asset-status-badge";
import { formatBytes, formatRelativeTime } from "@/lib/format";
import type { Asset } from "@/types";

interface ListProps {
  assets: Asset[];
  selected: Set<string>;
  onToggleSelect: (id: string) => void;
}

export function AssetList({ assets, selected, onToggleSelect }: ListProps) {
  const router = useRouter();
  return (
    <div className="overflow-x-auto rounded-xl border border-border">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-left text-xs text-muted-foreground">
            <th scope="col" className="w-10 p-3"><span className="sr-only">Select</span></th>
            <th scope="col" className="w-10 p-3"><span className="sr-only">Preview</span></th>
            <th scope="col" className="p-3 font-medium">Name</th>
            <th scope="col" className="p-3 font-medium">Type</th>
            <th scope="col" className="p-3 font-medium">Size</th>
            <th scope="col" className="p-3 font-medium">Date</th>
            <th scope="col" className="p-3 font-medium">Tags</th>
            <th scope="col" className="p-3 font-medium">Status</th>
          </tr>
        </thead>
        <tbody>
          {assets.map((asset) => (
            <tr
              key={asset.id}
              onClick={() => router.push(`/assets/${asset.id}`)}
              className={cn(
                "cursor-pointer border-b border-border last:border-0 hover:bg-muted/50",
                selected.has(asset.id) && "bg-primary/5",
              )}
            >
              <td className="p-3" onClick={(e) => e.stopPropagation()}>
                <Checkbox
                  checked={selected.has(asset.id)}
                  onCheckedChange={() => onToggleSelect(asset.id)}
                />
              </td>
              <td className="p-3">
                <div className="flex size-7 items-center justify-center rounded bg-muted">
                  <FileTypeIcon
                    mimeType={asset.mimeType}
                    className="size-3.5 text-muted-foreground"
                  />
                </div>
              </td>
              <td className="max-w-xs truncate p-3 font-medium">{asset.filename}</td>
              <td className="p-3 text-muted-foreground">
                {categoryLabel(asset.mimeType)}
              </td>
              <td className="p-3 text-muted-foreground">
                {formatBytes(asset.fileSizeBytes)}
              </td>
              <td className="p-3 text-muted-foreground">
                {formatRelativeTime(asset.createdAt)}
              </td>
              <td className="p-3">
                <div className="flex flex-wrap gap-1">
                  {asset.aiTags.slice(0, 2).map((t) => (
                    <span
                      key={t}
                      className="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                    >
                      {t}
                    </span>
                  ))}
                  {asset.aiTags.length > 2 && (
                    <span className="text-[10px] text-muted-foreground">
                      +{asset.aiTags.length - 2}
                    </span>
                  )}
                </div>
              </td>
              <td className="p-3">
                <AssetStatusBadge status={asset.status} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function AssetListSkeleton({ count = 8 }: { count?: number }) {
  return (
    <div className="flex flex-col gap-2 rounded-xl border border-border p-3">
      {Array.from({ length: count }).map((_, i) => (
        <div key={i} className="flex items-center gap-3">
          <Skeleton className="size-7 rounded" />
          <Skeleton className="h-4 flex-1" />
          <Skeleton className="h-4 w-16" />
          <Skeleton className="h-4 w-16" />
        </div>
      ))}
    </div>
  );
}
