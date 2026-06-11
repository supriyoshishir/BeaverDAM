"use client";

import { useQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { mapAsset } from "@/lib/mappers";
import type { Asset } from "@/types";

type Raw = Record<string, unknown>;

interface SearchResponse {
  hits?: { asset: Raw; download_url?: string }[];
  total?: number;
}

/** Full-text asset search (GET /api/v1/search). */
export function useAssetSearch(q: string, limit: number) {
  const term = q.trim();
  return useQuery<{ assets: Asset[]; total: number }>({
    queryKey: ["search", term, limit],
    enabled: term.length >= 2,
    queryFn: async () => {
      const res = await api.get<SearchResponse>(
        `/api/v1/search?q=${encodeURIComponent(term)}&limit=${limit}`,
      );
      const assets = (res.hits ?? []).map((h) => {
        const a = mapAsset(h.asset);
        if (h.download_url) a.downloadUrl = h.download_url;
        return a;
      });
      return { assets, total: res.total ?? assets.length };
    },
  });
}
