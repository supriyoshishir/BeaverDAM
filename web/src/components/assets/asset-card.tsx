"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { AlertTriangle, Download, FolderPlus, Loader2, Trash2 } from "lucide-react";

import { cn } from "@/lib/utils";
import { Checkbox } from "@/components/ui/checkbox";
import { FileTypeIcon } from "@/components/assets/file-type-icon";
import type { Asset } from "@/types";

export const AssetCard = React.forwardRef<
  HTMLDivElement,
  {
    asset: Asset;
    selected: boolean;
    onToggleSelect: (id: string) => void;
    onDownload: (asset: Asset) => void;
    onAddToCollection: (asset: Asset) => void;
    onDelete: (asset: Asset) => void;
    /** Roving tabindex: only the active card is in the tab order. */
    tabIndex?: number;
    /** Arrow-key navigation handled by the parent grid. */
    onKeyDown?: (e: React.KeyboardEvent) => void;
  }
>(function AssetCard(
  {
    asset,
    selected,
    onToggleSelect,
    onDownload,
    onAddToCollection,
    onDelete,
    tabIndex = -1,
    onKeyDown,
  },
  ref,
) {
  const router = useRouter();
  const ta = useTranslations("a11y");
  const tAssets = useTranslations("assets");
  const isImage = asset.mimeType.startsWith("image/");
  const ratio =
    isImage && asset.width && asset.height ? asset.width / asset.height : 1;
  const thumb = asset.thumbnailUrls?.medium ?? asset.thumbnailUrls?.small;
  const extraTags = Math.max(0, asset.aiTags.length - 3);

  function open() {
    router.push(`/assets/${asset.id}`);
  }

  function stop(e: React.MouseEvent) {
    e.stopPropagation();
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      open();
      return;
    }
    onKeyDown?.(e);
  }

  return (
    <div
      ref={ref}
      role="button"
      tabIndex={tabIndex}
      aria-label={ta("openAsset", { name: asset.filename })}
      onClick={open}
      onKeyDown={handleKeyDown}
      className={cn(
        "group relative mb-4 cursor-pointer break-inside-avoid overflow-hidden rounded-xl border bg-card transition-shadow hover:shadow-md",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
        selected ? "border-primary ring-2 ring-primary/30" : "border-border",
      )}
    >
      {/* Thumbnail / placeholder */}
      <div
        className="relative w-full overflow-hidden bg-muted"
        style={{ aspectRatio: ratio }}
      >
        {thumb ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={thumb} alt={asset.filename} className="size-full object-cover" />
        ) : (
          <div className="flex size-full items-center justify-center">
            <FileTypeIcon
              mimeType={asset.mimeType}
              className="size-8 text-muted-foreground/60"
            />
          </div>
        )}

        {(asset.status === "processing" || asset.status === "scanning") && (
          <div className="absolute inset-0 flex items-center justify-center bg-background/60">
            <Loader2 className="size-5 animate-spin text-muted-foreground" />
          </div>
        )}
        {asset.status === "quarantined" && (
          <div className="absolute right-2 top-2 rounded-full bg-destructive/90 p-1 text-white">
            <AlertTriangle className="size-3.5" />
          </div>
        )}

        {/* type badge corner */}
        <div className="absolute left-2 top-2 rounded-md bg-background/80 p-1 backdrop-blur-sm">
          <FileTypeIcon mimeType={asset.mimeType} className="size-3.5 text-foreground" />
        </div>

        {/* selection checkbox */}
        <div
          onClick={stop}
          className={cn(
            "absolute right-2 top-2 transition-opacity",
            selected ? "opacity-100" : "opacity-0 group-hover:opacity-100",
          )}
        >
          <div className="rounded bg-background/80 p-0.5 backdrop-blur-sm">
            <Checkbox checked={selected} onCheckedChange={() => onToggleSelect(asset.id)} />
          </div>
        </div>

        {/* hover overlay: filename + quick actions */}
        <div className="pointer-events-none absolute inset-x-0 bottom-0 flex items-end justify-between gap-2 bg-gradient-to-t from-black/70 to-transparent p-2 opacity-0 transition-opacity group-hover:opacity-100">
          <span className="pointer-events-none line-clamp-2 text-xs font-medium text-white">
            {asset.filename}
          </span>
          <div className="pointer-events-auto flex shrink-0 gap-1" onClick={stop}>
            <OverlayButton title={ta("downloadAsset")} onClick={() => onDownload(asset)}>
              <Download className="size-3.5" />
            </OverlayButton>
            <OverlayButton title={ta("addToCollection")} onClick={() => onAddToCollection(asset)}>
              <FolderPlus className="size-3.5" />
            </OverlayButton>
            <OverlayButton title={ta("deleteAsset")} onClick={() => onDelete(asset)}>
              <Trash2 className="size-3.5" />
            </OverlayButton>
          </div>
        </div>
      </div>

      {/* tag pills */}
      {asset.aiTags.length > 0 && (
        <div className="flex flex-wrap gap-1 p-2">
          {asset.aiTags.slice(0, 3).map((t) => (
            <span
              key={t}
              className="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
            >
              {t}
            </span>
          ))}
          {extraTags > 0 && (
            <span className="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
              {tAssets("moreTags", { count: extraTags })}
            </span>
          )}
        </div>
      )}
    </div>
  );
});

function OverlayButton({
  title,
  onClick,
  children,
}: {
  title: string;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      title={title}
      aria-label={title}
      onClick={onClick}
      className="rounded-md bg-white/90 p-1.5 text-zinc-800 transition-colors hover:bg-white"
    >
      {children}
    </button>
  );
}
