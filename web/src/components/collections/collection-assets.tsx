"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { GripVertical, X } from "lucide-react";

import { cn } from "@/lib/utils";
import { FileTypeIcon } from "@/components/assets/file-type-icon";
import type { Asset } from "@/types";

/** Asset grid for a collection with drag-to-reorder and remove (native HTML5 DnD). */
export function CollectionAssets({
  assets,
  canEdit,
  onRemove,
  onReorder,
}: {
  assets: Asset[];
  canEdit: boolean;
  onRemove: (id: string) => void;
  onReorder: (orderedIds: string[]) => void;
}) {
  const router = useRouter();
  const [order, setOrder] = React.useState<Asset[]>(assets);
  const dragIndex = React.useRef<number | null>(null);

  // Keep local order in sync when the underlying asset set changes (render-time
  // prop sync, avoiding setState-in-effect).
  const [prevAssets, setPrevAssets] = React.useState(assets);
  if (assets !== prevAssets) {
    setPrevAssets(assets);
    setOrder(assets);
  }

  function handleDrop(targetIndex: number) {
    const from = dragIndex.current;
    dragIndex.current = null;
    if (from === null || from === targetIndex) return;
    const next = [...order];
    const [moved] = next.splice(from, 1);
    next.splice(targetIndex, 0, moved);
    setOrder(next);
    onReorder(next.map((a) => a.id));
  }

  return (
    <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
      {order.map((asset, i) => (
        <div
          key={asset.id}
          draggable={canEdit}
          onDragStart={() => (dragIndex.current = i)}
          onDragOver={(e) => e.preventDefault()}
          onDrop={() => handleDrop(i)}
          className={cn(
            "group relative overflow-hidden rounded-xl border border-border bg-card",
            canEdit && "cursor-grab active:cursor-grabbing",
          )}
        >
          <button
            onClick={() => router.push(`/assets/${asset.id}`)}
            className="flex aspect-square w-full items-center justify-center bg-muted"
          >
            {asset.thumbnailUrls?.medium ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={asset.thumbnailUrls.medium}
                alt={asset.filename}
                className="size-full object-cover"
              />
            ) : (
              <FileTypeIcon mimeType={asset.mimeType} className="size-8 text-muted-foreground/60" />
            )}
          </button>

          {canEdit && (
            <>
              <span className="absolute left-1.5 top-1.5 rounded bg-background/80 p-1 opacity-0 backdrop-blur-sm group-hover:opacity-100">
                <GripVertical className="size-3.5 text-muted-foreground" />
              </span>
              <button
                onClick={() => onRemove(asset.id)}
                title="Remove from collection"
                aria-label="Remove from collection"
                className="absolute right-1.5 top-1.5 rounded bg-background/80 p-1 opacity-0 backdrop-blur-sm hover:text-destructive group-hover:opacity-100"
              >
                <X className="size-3.5" />
              </button>
            </>
          )}

          <p className="truncate p-2 text-xs">{asset.filename}</p>
        </div>
      ))}
    </div>
  );
}
