"use client";

import { useInfiniteQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { mapAsset } from "@/lib/mappers";
import {
  applyClientFilters,
  buildAssetQuery,
  type AssetFilters,
} from "@/lib/asset-filters";
import type { Asset } from "@/types";

const PAGE_SIZE = 40;

export function assetsQueryKey(filters: AssetFilters) {
  // Only the server-expressible parts affect fetching; client-side narrowing
  // (type set, dates) is applied after, so include everything for correctness.
  return ["assets", filters] as const;
}

export function useAssetsInfinite(filters: AssetFilters) {
  return useInfiniteQuery({
    queryKey: assetsQueryKey(filters),
    initialPageParam: null as string | null,
    queryFn: async ({ pageParam }) => {
      const qs = buildAssetQuery(filters, pageParam, PAGE_SIZE);
      const page = await api.list<Record<string, unknown>>(`/api/v1/assets?${qs}`);
      return {
        assets: page.items.map(mapAsset),
        nextCursor: page.nextCursor ?? null,
        hasMore: page.hasMore,
      };
    },
    getNextPageParam: (last) => (last.hasMore ? last.nextCursor : undefined),
  });
}

/** Flatten infinite-query pages and apply client-side type/date narrowing. */
export function selectAssets(
  pages: { assets: Asset[] }[] | undefined,
  filters: AssetFilters,
): Asset[] {
  const all = (pages ?? []).flatMap((p) => p.assets);
  return applyClientFilters(all, filters);
}
