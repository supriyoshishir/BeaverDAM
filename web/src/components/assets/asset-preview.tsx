"use client";

import * as React from "react";
import { Download, ZoomIn, ZoomOut } from "lucide-react";

import { Button } from "@/components/ui/button";
import { FileTypeIcon } from "@/components/assets/file-type-icon";
import { categorize } from "@/lib/file-types";
import { triggerDownload } from "@/lib/download";
import type { Asset } from "@/types";

/** Preview surface for an asset, switching on file category. */
export function AssetPreview({ asset }: { asset: Asset }) {
  const url = asset.downloadUrl;
  const category = categorize(asset.mimeType);

  if (!url) {
    return (
      <PreviewFrame>
        <Placeholder asset={asset} />
      </PreviewFrame>
    );
  }

  switch (category) {
    case "image":
      return (
        <PreviewFrame>
          <ImagePreview url={url} alt={asset.filename} />
        </PreviewFrame>
      );
    case "video":
      return (
        <PreviewFrame>
          <video src={url} controls className="max-h-[70vh] w-full rounded-lg" />
        </PreviewFrame>
      );
    case "audio":
      return (
        <PreviewFrame>
          <div className="flex w-full flex-col items-center gap-4 p-8">
            <FileTypeIcon mimeType={asset.mimeType} className="size-12 text-muted-foreground" />
            <audio src={url} controls className="w-full max-w-md" />
          </div>
        </PreviewFrame>
      );
    case "document":
      if (asset.mimeType === "application/pdf") {
        return (
          <PreviewFrame>
            <iframe src={url} title={asset.filename} className="h-[70vh] w-full rounded-lg" />
          </PreviewFrame>
        );
      }
      return (
        <PreviewFrame>
          <Placeholder asset={asset} downloadUrl={url} />
        </PreviewFrame>
      );
    default:
      return (
        <PreviewFrame>
          <Placeholder asset={asset} downloadUrl={url} />
        </PreviewFrame>
      );
  }
}

function PreviewFrame({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-[300px] items-center justify-center overflow-hidden rounded-xl border border-border bg-muted/30 p-4">
      {children}
    </div>
  );
}

function ImagePreview({ url, alt }: { url: string; alt: string }) {
  const [zoom, setZoom] = React.useState(1);
  return (
    <div className="relative flex w-full items-center justify-center">
      <div className="absolute right-2 top-2 z-10 flex gap-1">
        <Button
          size="icon"
          variant="outline"
          onClick={() => setZoom((z) => Math.min(4, z + 0.5))}
          aria-label="Zoom in"
        >
          <ZoomIn className="size-4" />
        </Button>
        <Button
          size="icon"
          variant="outline"
          onClick={() => setZoom((z) => Math.max(1, z - 0.5))}
          aria-label="Zoom out"
        >
          <ZoomOut className="size-4" />
        </Button>
      </div>
      <div className="max-h-[70vh] overflow-auto">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={url}
          alt={alt}
          style={{ transform: `scale(${zoom})`, transformOrigin: "top center" }}
          className="max-h-[70vh] w-auto object-contain transition-transform"
        />
      </div>
    </div>
  );
}

function Placeholder({ asset, downloadUrl }: { asset: Asset; downloadUrl?: string }) {
  return (
    <div className="flex flex-col items-center gap-4 p-10 text-center">
      <FileTypeIcon mimeType={asset.mimeType} className="size-14 text-muted-foreground" />
      <p className="max-w-xs truncate text-sm font-medium">{asset.filename}</p>
      {downloadUrl ? (
        <Button variant="outline" size="sm" onClick={() => triggerDownload(downloadUrl, asset.filename)}>
          <Download className="size-4" />
          Download to view
        </Button>
      ) : (
        <p className="text-xs text-muted-foreground">Preview unavailable</p>
      )}
    </div>
  );
}
