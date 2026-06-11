"use client";

import { Download, FolderPlus, Trash2, X } from "lucide-react";

import { Button } from "@/components/ui/button";

export function BulkActionBar({
  selectedCount,
  totalLoaded,
  onSelectAll,
  onClear,
  onDownload,
  onAddToCollection,
  onDelete,
}: {
  selectedCount: number;
  totalLoaded: number;
  onSelectAll: () => void;
  onClear: () => void;
  onDownload: () => void;
  onAddToCollection: () => void;
  onDelete: () => void;
}) {
  if (selectedCount === 0) return null;
  return (
    <div className="fixed inset-x-0 bottom-4 z-40 flex justify-center px-4">
      <div className="flex items-center gap-3 rounded-xl border border-border bg-card px-3 py-2 shadow-lg">
        <span className="text-sm font-medium">
          {selectedCount} selected
        </span>
        <div className="h-4 w-px bg-border" />
        <button onClick={onSelectAll} className="text-xs text-primary hover:underline">
          Select all ({totalLoaded})
        </button>
        <button onClick={onClear} className="text-xs text-muted-foreground hover:text-foreground">
          Clear
        </button>
        <div className="h-4 w-px bg-border" />
        <Button size="sm" variant="ghost" onClick={onAddToCollection}>
          <FolderPlus className="size-4" />
          Add to collection
        </Button>
        <Button size="sm" variant="ghost" onClick={onDownload}>
          <Download className="size-4" />
          Download
        </Button>
        <Button size="sm" variant="ghost" className="text-destructive" onClick={onDelete}>
          <Trash2 className="size-4" />
          Delete
        </Button>
        <button
          onClick={onClear}
          className="ml-1 rounded-md p-1 text-muted-foreground hover:bg-muted"
          aria-label="Clear selection"
        >
          <X className="size-4" />
        </button>
      </div>
    </div>
  );
}
