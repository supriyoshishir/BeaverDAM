"use client";

import * as React from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Loader2, Upload } from "lucide-react";

import { Button } from "@/components/ui/button";
import { api } from "@/lib/api";
import { useViewStore } from "@/lib/store/view";
import {
  DEFAULT_FILTERS,
  activeFilterCount as countActive,
  type AssetFilters,
} from "@/lib/asset-filters";
import { useAssetsInfinite, selectAssets } from "@/hooks/use-assets";
import { useUploadStore } from "@/lib/upload";
import { downloadAssets } from "@/lib/download";
import type { Asset } from "@/types";

import { AssetToolbar } from "@/components/assets/asset-toolbar";
import { AssetFiltersPanel } from "@/components/assets/asset-filters-panel";
import { ActiveFilterChips } from "@/components/assets/active-filter-chips";
import { AssetGrid, AssetGridSkeleton } from "@/components/assets/asset-grid";
import { AssetList, AssetListSkeleton } from "@/components/assets/asset-list";
import { BulkActionBar } from "@/components/assets/bulk-action-bar";
import { UploadDropzone } from "@/components/assets/upload-dropzone";
import { UploadPanel } from "@/components/assets/upload-panel";
import { AddToCollectionDialog } from "@/components/assets/add-to-collection-dialog";
import { ConfirmDialog } from "@/components/assets/confirm-dialog";

export default function AssetsPage() {
  const qc = useQueryClient();
  const { assetView, setAssetView } = useViewStore();

  const [filters, setFilters] = React.useState<AssetFilters>(DEFAULT_FILTERS);
  const [showFilters, setShowFilters] = React.useState(false);
  const [selected, setSelected] = React.useState<Set<string>>(new Set());

  // Dialog state.
  const [collectionDialog, setCollectionDialog] = React.useState<string[] | null>(null);
  const [deleteDialog, setDeleteDialog] = React.useState<string[] | null>(null);
  const [deleting, setDeleting] = React.useState(false);

  const query = useAssetsInfinite(filters);
  const assets = React.useMemo(
    () => selectAssets(query.data?.pages, filters),
    [query.data, filters],
  );

  // Wire upload completion → refresh the grid.
  const setOnComplete = useUploadStore((s) => s.setOnComplete);
  React.useEffect(() => {
    setOnComplete(() => qc.invalidateQueries({ queryKey: ["assets"] }));
  }, [qc, setOnComplete]);

  // Infinite scroll sentinel.
  const sentinel = React.useRef<HTMLDivElement>(null);
  React.useEffect(() => {
    const el = sentinel.current;
    if (!el) return;
    const obs = new IntersectionObserver((entries) => {
      if (entries[0].isIntersecting && query.hasNextPage && !query.isFetchingNextPage) {
        query.fetchNextPage();
      }
    });
    obs.observe(el);
    return () => obs.disconnect();
  }, [query]);

  // ── Selection helpers ──────────────────────────────────────────────────────
  const toggleSelect = React.useCallback((id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }, []);
  const selectAll = () => setSelected(new Set(assets.map((a) => a.id)));
  const clearSelection = () => setSelected(new Set());

  // ── Filters ────────────────────────────────────────────────────────────────
  const patchFilters = (patch: Partial<AssetFilters>) =>
    setFilters((f) => ({ ...f, ...patch }));
  const clearFilters = () => setFilters(DEFAULT_FILTERS);

  // ── Upload picker ──────────────────────────────────────────────────────────
  const fileInput = React.useRef<HTMLInputElement>(null);
  const enqueue = useUploadStore((s) => s.enqueue);
  function onPickFiles(e: React.ChangeEvent<HTMLInputElement>) {
    const files = Array.from(e.target.files ?? []);
    if (files.length) enqueue(files);
    e.target.value = "";
  }

  // ── Actions ────────────────────────────────────────────────────────────────
  const onDownload = (a: Asset) => void downloadAssets([a.id]);
  const onBulkDownload = () => void downloadAssets([...selected]);

  async function confirmDelete() {
    if (!deleteDialog) return;
    setDeleting(true);
    try {
      if (deleteDialog.length === 1) {
        await api.delete(`/api/v1/assets/${deleteDialog[0]}`);
      } else {
        await api.post("/api/v1/assets/bulk/delete", {
          asset_ids: deleteDialog,
          permanent: false,
        });
      }
      await qc.invalidateQueries({ queryKey: ["assets"] });
      clearSelection();
      setDeleteDialog(null);
    } finally {
      setDeleting(false);
    }
  }

  const isInitialLoading = query.isLoading;

  return (
    <div className="mx-auto max-w-7xl p-6">
      <UploadDropzone />
      <UploadPanel />

      <div className="mb-4 flex items-center justify-between">
        <h1 className="font-heading text-2xl font-semibold tracking-tight">Assets</h1>
        <div>
          <input ref={fileInput} type="file" multiple hidden onChange={onPickFiles} />
          <Button onClick={() => fileInput.current?.click()}>
            <Upload className="size-4" />
            Upload
          </Button>
        </div>
      </div>

      <div className="flex flex-col gap-3">
        <AssetToolbar
          view={assetView}
          onViewChange={setAssetView}
          sort={filters.sort}
          onSortChange={(sort) => patchFilters({ sort })}
          onToggleFilters={() => setShowFilters((v) => !v)}
          activeFilterCount={countActive(filters)}
          count={assets.length}
          hasMore={query.hasNextPage ?? false}
        />

        {showFilters && (
          <AssetFiltersPanel filters={filters} onChange={patchFilters} />
        )}

        <ActiveFilterChips
          filters={filters}
          onChange={patchFilters}
          onClearAll={clearFilters}
        />

        {/* Results */}
        {isInitialLoading ? (
          assetView === "grid" ? (
            <AssetGridSkeleton />
          ) : (
            <AssetListSkeleton />
          )
        ) : query.isError ? (
          <div className="py-20 text-center text-sm text-destructive">
            Failed to load assets.
          </div>
        ) : assets.length === 0 ? (
          <div className="flex flex-col items-center gap-3 py-24 text-center">
            <p className="text-sm text-muted-foreground">No assets match your filters.</p>
            <Button variant="outline" size="sm" onClick={() => fileInput.current?.click()}>
              <Upload className="size-3.5" />
              Upload assets
            </Button>
          </div>
        ) : assetView === "grid" ? (
          <AssetGrid
            assets={assets}
            selected={selected}
            onToggleSelect={toggleSelect}
            onDownload={onDownload}
            onAddToCollection={(a) => setCollectionDialog([a.id])}
            onDelete={(a) => setDeleteDialog([a.id])}
          />
        ) : (
          <AssetList assets={assets} selected={selected} onToggleSelect={toggleSelect} />
        )}

        {/* Infinite scroll sentinel + spinner */}
        <div ref={sentinel} className="h-10" />
        {query.isFetchingNextPage && (
          <div className="flex justify-center py-4">
            <Loader2 className="size-5 animate-spin text-muted-foreground" />
          </div>
        )}
      </div>

      <BulkActionBar
        selectedCount={selected.size}
        totalLoaded={assets.length}
        onSelectAll={selectAll}
        onClear={clearSelection}
        onDownload={onBulkDownload}
        onAddToCollection={() => setCollectionDialog([...selected])}
        onDelete={() => setDeleteDialog([...selected])}
      />

      <AddToCollectionDialog
        open={collectionDialog !== null}
        onOpenChange={(v) => !v && setCollectionDialog(null)}
        assetIds={collectionDialog ?? []}
        onAdded={clearSelection}
      />

      <ConfirmDialog
        open={deleteDialog !== null}
        onOpenChange={(v) => !v && setDeleteDialog(null)}
        title={`Delete ${deleteDialog?.length ?? 0} ${
          (deleteDialog?.length ?? 0) === 1 ? "asset" : "assets"
        }?`}
        description="The asset will be archived. This can be undone by an administrator."
        confirmLabel="Delete"
        destructive
        loading={deleting}
        onConfirm={confirmDelete}
      />
    </div>
  );
}
