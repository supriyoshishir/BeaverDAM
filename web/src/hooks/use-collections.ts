"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, request } from "@/lib/api";
import { mapAsset, mapCollection } from "@/lib/mappers";
import type { Asset, Collection } from "@/types";

type Raw = Record<string, unknown>;

export function useCollections() {
  return useQuery<Collection[]>({
    queryKey: ["collections", "flat"],
    queryFn: async () => {
      const data = await api.get<Raw[]>("/api/v1/collections?flat=true");
      return (data ?? []).map(mapCollection);
    },
  });
}

export interface CollectionDetail {
  collection: Collection;
  assets: Asset[];
}

export function useCollection(id: string) {
  return useQuery<CollectionDetail>({
    queryKey: ["collection", id],
    queryFn: async () => {
      const raw = await api.get<{ collection: Raw; assets: Raw[] }>(
        `/api/v1/collections/${id}`,
      );
      return {
        collection: mapCollection(raw.collection),
        assets: (raw.assets ?? []).map(mapAsset),
      };
    },
  });
}

export interface CreateCollectionInput {
  name: string;
  description?: string;
  parentId?: string | null;
  isPublic: boolean;
}

export function useCreateCollection() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateCollectionInput) =>
      api.post("/api/v1/collections", {
        name: input.name,
        description: input.description ?? "",
        parent_id: input.parentId ?? null,
        is_public: input.isPublic,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["collections"] }),
  });
}

export interface UpdateCollectionInput {
  name?: string;
  description?: string;
  isPublic?: boolean;
  parentId?: string | null;
}

export function useUpdateCollection(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: UpdateCollectionInput) =>
      request(`/api/v1/collections/${id}`, {
        method: "PUT",
        body: {
          name: input.name,
          description: input.description,
          is_public: input.isPublic,
          parent_id: input.parentId,
        },
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["collection", id] });
      qc.invalidateQueries({ queryKey: ["collections"] });
    },
  });
}

export function useDeleteCollection() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/collections/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["collections"] }),
  });
}

export function useAddAssetsToCollection(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (assetIds: string[]) =>
      api.post(`/api/v1/collections/${id}/assets`, {
        asset_ids: assetIds,
        sort_order_start: 0,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["collection", id] });
      qc.invalidateQueries({ queryKey: ["collections"] });
    },
  });
}

export function useRemoveAssetsFromCollection(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (assetIds: string[]) =>
      request(`/api/v1/collections/${id}/assets`, {
        method: "DELETE",
        body: { asset_ids: assetIds },
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["collection", id] });
      qc.invalidateQueries({ queryKey: ["collections"] });
    },
  });
}

export function useReorderCollectionAssets(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (assetIds: string[]) =>
      request(`/api/v1/collections/${id}/assets/reorder`, {
        method: "PUT",
        body: { asset_ids: assetIds },
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["collection", id] }),
  });
}
