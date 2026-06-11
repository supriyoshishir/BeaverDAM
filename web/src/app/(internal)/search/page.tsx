"use client";

import * as React from "react";
import { useSearchParams } from "next/navigation";
import { SearchX } from "lucide-react";

import { useAssetSearch } from "@/hooks/use-search";
import { downloadAssets } from "@/lib/download";
import { AssetGrid, AssetGridSkeleton } from "@/components/assets/asset-grid";

export default function SearchPage() {
  return (
    <React.Suspense fallback={<div className="p-6"><AssetGridSkeleton /></div>}>
      <SearchInner />
    </React.Suspense>
  );
}

function SearchInner() {
  const params = useSearchParams();
  const q = params.get("q") ?? "";
  const { data, isLoading } = useAssetSearch(q, 50);
  const assets = data?.assets ?? [];
  const noop = () => {};

  return (
    <div className="mx-auto max-w-7xl p-6">
      <h1 className="font-heading text-2xl font-semibold tracking-tight">Search</h1>
      <p className="mb-6 text-sm text-muted-foreground">
        {q ? (
          <>
            Results for <span className="font-medium text-foreground">“{q}”</span>
            {data ? ` · ${data.total} found` : ""}
          </>
        ) : (
          "Type a query in the search bar above."
        )}
      </p>

      {q.trim().length < 2 ? null : isLoading ? (
        <AssetGridSkeleton />
      ) : assets.length === 0 ? (
        <div className="flex flex-col items-center gap-3 py-24 text-center">
          <div className="flex size-12 items-center justify-center rounded-full bg-muted">
            <SearchX className="size-5 text-muted-foreground" />
          </div>
          <p className="text-sm font-medium">No assets match “{q}”</p>
          <p className="text-sm text-muted-foreground">
            Try different keywords or check your spelling.
          </p>
        </div>
      ) : (
        <AssetGrid
          assets={assets}
          selected={new Set()}
          onToggleSelect={noop}
          onDownload={(a) => void downloadAssets([a.id])}
          onAddToCollection={noop}
          onDelete={noop}
        />
      )}
    </div>
  );
}
