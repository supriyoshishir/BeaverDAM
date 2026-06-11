"use client";

import * as React from "react";
import {
  AlertCircle,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Loader2,
  X,
} from "lucide-react";

import { useTranslations } from "next-intl";

import { Progress } from "@/components/ui/progress";
import { formatBytes } from "@/lib/format";
import { isFinished, useUploadStore, type UploadItem } from "@/lib/upload";

export function UploadPanel() {
  const ta = useTranslations("assets");
  const tc = useTranslations("common");
  const t11y = useTranslations("a11y");
  const items = useUploadStore((s) => s.items);
  const minimized = useUploadStore((s) => s.minimized);
  const setMinimized = useUploadStore((s) => s.setMinimized);
  const cancel = useUploadStore((s) => s.cancel);
  const remove = useUploadStore((s) => s.remove);
  const clearFinished = useUploadStore((s) => s.clearFinished);

  const allSettled = items.length > 0 && items.every((it) => isFinished(it.status));
  const doneCount = items.filter((it) => it.status === "done").length;

  // Auto-hide 5s after everything settles.
  React.useEffect(() => {
    if (!allSettled) return;
    const t = setTimeout(() => clearFinished(), 5000);
    return () => clearTimeout(t);
  }, [allSettled, clearFinished]);

  if (items.length === 0) return null;

  return (
    <div
      role="region"
      aria-label={t11y("uploadProgress")}
      className="fixed bottom-4 right-4 z-50 w-80 overflow-hidden rounded-xl border border-border bg-card shadow-lg"
    >
      <div className="flex items-center justify-between border-b border-border px-3 py-2">
        <span className="text-sm font-medium" aria-live="polite">
          {allSettled
            ? ta("uploadedOf", { done: doneCount, total: items.length })
            : ta("uploadingOf", { done: doneCount, total: items.length })}
        </span>
        <div className="flex items-center gap-1">
          <button
            onClick={() => setMinimized(!minimized)}
            className="rounded p-1 text-muted-foreground hover:bg-muted"
            aria-label={minimized ? t11y("expand") : t11y("minimize")}
          >
            {minimized ? <ChevronUp className="size-4" /> : <ChevronDown className="size-4" />}
          </button>
          <button
            onClick={clearFinished}
            className="rounded p-1 text-muted-foreground hover:bg-muted"
            aria-label={tc("close")}
          >
            <X className="size-4" />
          </button>
        </div>
      </div>

      {!minimized && (
        <div className="max-h-72 overflow-y-auto p-2">
          {items.map((item) => (
            <UploadRow
              key={item.id}
              item={item}
              onCancel={() => cancel(item.id)}
              onRemove={() => remove(item.id)}
            />
          ))}
        </div>
      )}
    </div>
  );
}

function UploadRow({
  item,
  onCancel,
  onRemove,
}: {
  item: UploadItem;
  onCancel: () => void;
  onRemove: () => void;
}) {
  const tc = useTranslations("common");
  return (
    <div className="flex flex-col gap-1 rounded-lg px-2 py-2 hover:bg-muted/50">
      <div className="flex items-center gap-2">
        <StatusIcon status={item.status} />
        <span className="min-w-0 flex-1 truncate text-sm">{item.filename}</span>
        {item.status === "uploading" ? (
          <button
            onClick={onCancel}
            className="text-xs text-muted-foreground hover:text-foreground"
          >
            {tc("cancel")}
          </button>
        ) : (
          <button
            onClick={onRemove}
            className="rounded p-0.5 text-muted-foreground hover:text-foreground"
            aria-label={tc("remove")}
          >
            <X className="size-3.5" />
          </button>
        )}
      </div>

      {item.status === "uploading" && (
        <div className="flex items-center gap-2">
          <Progress value={item.progress} className="h-1.5" />
          <span className="w-9 text-right text-[11px] text-muted-foreground">
            {item.progress}%
          </span>
        </div>
      )}

      <div className="flex items-center justify-between text-[11px] text-muted-foreground">
        <span>{formatBytes(item.size)}</span>
        <span className="capitalize">
          {item.status === "error" ? item.error ?? "Error" : item.status}
        </span>
      </div>
    </div>
  );
}

function StatusIcon({ status }: { status: UploadItem["status"] }) {
  switch (status) {
    case "done":
      return <CheckCircle2 className="size-4 text-green-600" />;
    case "error":
      return <AlertCircle className="size-4 text-destructive" />;
    case "processing":
    case "uploading":
    case "queued":
      return <Loader2 className="size-4 animate-spin text-primary" />;
    default:
      return <X className="size-4 text-muted-foreground" />;
  }
}
