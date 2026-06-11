"use client";

import * as React from "react";
import { Check, Loader2 } from "lucide-react";

import {
  Dialog,
  DialogBody,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { DEFAULT_FILTERS } from "@/lib/asset-filters";
import { selectAssets, useAssetsInfinite } from "@/hooks/use-assets";
import { FileTypeIcon } from "@/components/assets/file-type-icon";

export function AssetPickerDialog({
  open,
  onOpenChange,
  onConfirm,
  excludeIds = [],
  busy,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  onConfirm: (ids: string[]) => void;
  excludeIds?: string[];
  busy?: boolean;
}) {
  const query = useAssetsInfinite(DEFAULT_FILTERS);
  const all = selectAssets(query.data?.pages, DEFAULT_FILTERS);
  const exclude = new Set(excludeIds);
  const assets = all.filter((a) => !exclude.has(a.id));

  const [selected, setSelected] = React.useState<Set<string>>(new Set());
  // Reset the selection when the dialog closes (render-time sync).
  const [wasOpen, setWasOpen] = React.useState(open);
  if (open !== wasOpen) {
    setWasOpen(open);
    if (!open) setSelected(new Set());
  }

  function toggle(id: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange} widthClassName="max-w-2xl">
      <div>
        <DialogHeader>
          <DialogTitle>Add assets</DialogTitle>
          <DialogDescription>Select assets to add to this collection.</DialogDescription>
        </DialogHeader>
        <DialogBody>
          {query.isLoading ? (
            <div className="flex justify-center py-10">
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            </div>
          ) : assets.length === 0 ? (
            <p className="py-10 text-center text-sm text-muted-foreground">
              No assets available to add.
            </p>
          ) : (
            <div className="grid max-h-[50vh] grid-cols-3 gap-2 overflow-y-auto sm:grid-cols-4">
              {assets.map((a) => {
                const isSel = selected.has(a.id);
                return (
                  <button
                    key={a.id}
                    onClick={() => toggle(a.id)}
                    className={cn(
                      "relative flex aspect-square flex-col items-center justify-center gap-1 rounded-lg border p-2 text-center transition-colors",
                      isSel ? "border-primary ring-2 ring-primary/30" : "border-border hover:bg-muted",
                    )}
                  >
                    {isSel && (
                      <span className="absolute right-1 top-1 flex size-4 items-center justify-center rounded-full bg-primary text-primary-foreground">
                        <Check className="size-3" />
                      </span>
                    )}
                    <FileTypeIcon mimeType={a.mimeType} className="size-6 text-muted-foreground" />
                    <span className="line-clamp-2 text-[11px]">{a.filename}</span>
                  </button>
                );
              })}
            </div>
          )}
          {query.hasNextPage && (
            <div className="mt-2 text-center">
              <Button
                variant="ghost"
                size="sm"
                onClick={() => query.fetchNextPage()}
                disabled={query.isFetchingNextPage}
              >
                {query.isFetchingNextPage && <Loader2 className="size-4 animate-spin" />}
                Load more
              </Button>
            </div>
          )}
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button
            disabled={selected.size === 0 || busy}
            onClick={() => onConfirm([...selected])}
          >
            {busy && <Loader2 className="size-4 animate-spin" />}
            Add {selected.size > 0 ? selected.size : ""}
          </Button>
        </DialogFooter>
      </div>
    </Dialog>
  );
}
