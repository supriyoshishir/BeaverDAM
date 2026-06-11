"use client";

import * as React from "react";
import { useTranslations } from "next-intl";

import { Skeleton } from "@/components/ui/skeleton";
import { AssetCard } from "@/components/assets/asset-card";
import type { Asset } from "@/types";

interface GridProps {
  assets: Asset[];
  selected: Set<string>;
  onToggleSelect: (id: string) => void;
  onDownload: (a: Asset) => void;
  onAddToCollection: (a: Asset) => void;
  onDelete: (a: Asset) => void;
}

export function AssetGrid({
  assets,
  selected,
  onToggleSelect,
  onDownload,
  onAddToCollection,
  onDelete,
}: GridProps) {
  // Roving tabindex: the grid is a single tab stop and arrow keys move focus
  // between cards (WCAG 2.1.1 keyboard operation).
  const t = useTranslations("assets");
  const [rawActiveIndex, setActiveIndex] = React.useState(0);
  const cardRefs = React.useRef<(HTMLDivElement | null)[]>([]);

  // Clamp during render so a shrinking asset list never leaves the grid without
  // a tabbable card (avoids a setState-in-effect cascade).
  const activeIndex = Math.min(rawActiveIndex, Math.max(0, assets.length - 1));

  function focusCard(index: number) {
    const clamped = Math.max(0, Math.min(assets.length - 1, index));
    setActiveIndex(clamped);
    cardRefs.current[clamped]?.focus();
  }

  /** Estimate the column count from the rendered card geometry so Up/Down
   *  move a full row, falling back to single-step when measurement fails. */
  function columnCount(): number {
    const first = cardRefs.current[0];
    if (!first) return 1;
    const top = first.offsetTop;
    let cols = 0;
    for (const el of cardRefs.current) {
      if (el && el.offsetTop === top) cols++;
      else if (el) break;
    }
    return Math.max(1, cols);
  }

  function handleKeyDown(index: number) {
    return (e: React.KeyboardEvent) => {
      switch (e.key) {
        case "ArrowRight":
          e.preventDefault();
          focusCard(index + 1);
          break;
        case "ArrowLeft":
          e.preventDefault();
          focusCard(index - 1);
          break;
        case "ArrowDown":
          e.preventDefault();
          focusCard(index + columnCount());
          break;
        case "ArrowUp":
          e.preventDefault();
          focusCard(index - columnCount());
          break;
        case "Home":
          e.preventDefault();
          focusCard(0);
          break;
        case "End":
          e.preventDefault();
          focusCard(assets.length - 1);
          break;
      }
    };
  }

  return (
    <div
      role="grid"
      aria-label={t("title")}
      className="columns-1 gap-4 sm:columns-2 md:columns-3 lg:columns-4 xl:columns-5"
    >
      {assets.map((asset, i) => (
        <AssetCard
          key={asset.id}
          ref={(el) => {
            cardRefs.current[i] = el;
          }}
          asset={asset}
          selected={selected.has(asset.id)}
          onToggleSelect={onToggleSelect}
          onDownload={onDownload}
          onAddToCollection={onAddToCollection}
          onDelete={onDelete}
          tabIndex={i === activeIndex ? 0 : -1}
          onKeyDown={handleKeyDown(i)}
        />
      ))}
    </div>
  );
}

export function AssetGridSkeleton({ count = 12 }: { count?: number }) {
  // Varied heights to mimic the masonry layout while loading.
  const heights = [180, 240, 200, 280, 160, 220];
  return (
    <div className="columns-1 gap-4 sm:columns-2 md:columns-3 lg:columns-4 xl:columns-5">
      {Array.from({ length: count }).map((_, i) => (
        <Skeleton
          key={i}
          className="mb-4 w-full rounded-xl"
          style={{ height: heights[i % heights.length] }}
        />
      ))}
    </div>
  );
}
