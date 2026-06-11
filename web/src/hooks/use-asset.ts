"use client";

import {
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { api, request } from "@/lib/api";
import {
  mapAsset,
  mapAssetVersion,
  mapComment,
  mapShareLink,
  mapTag,
  mapWorkflowDefinition,
} from "@/lib/mappers";
import type {
  Asset,
  AssetVersion,
  Comment,
  ShareLink,
  Tag,
  WorkflowDefinition,
} from "@/types";

type Raw = Record<string, unknown>;

// ── Asset detail (asset + versions) ───────────────────────────────────────────

export interface AssetDetail {
  asset: Asset;
  versions: AssetVersion[];
}

export function useAsset(id: string) {
  return useQuery<AssetDetail>({
    queryKey: ["asset", id],
    queryFn: async () => {
      const raw = await api.get<Raw>(`/api/v1/assets/${id}`);
      const versions = Array.isArray(raw.versions)
        ? (raw.versions as Raw[]).map(mapAssetVersion)
        : [];
      return { asset: mapAsset(raw), versions };
    },
  });
}

export function useAssetVersions(id: string) {
  return useQuery<AssetVersion[]>({
    queryKey: ["asset", id, "versions"],
    queryFn: async () => {
      const data = await api.get<Raw[]>(`/api/v1/assets/${id}/versions`);
      return (data ?? []).map(mapAssetVersion);
    },
  });
}

// ── Tags ───────────────────────────────────────────────────────────────────────
//
// There is no GET tags-for-asset endpoint. POSTing an empty attach payload is an
// idempotent no-op that returns the asset's current tag list, so we use it to
// read tags. Requires asset:edit (the route's permission); viewers fall back to
// the AI tags carried on the asset itself.

export function useAssetTags(id: string, enabled: boolean) {
  return useQuery<Tag[]>({
    queryKey: ["asset", id, "tags"],
    enabled,
    queryFn: async () => {
      const data = await api.post<Raw[]>(`/api/v1/assets/${id}/tags`, {
        tag_ids: [],
        new_tags: [],
      });
      return (data ?? []).map(mapTag);
    },
  });
}

export function useAddTags(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (input: { tagIds?: string[]; newTags?: string[] }) => {
      const data = await api.post<Raw[]>(`/api/v1/assets/${id}/tags`, {
        tag_ids: input.tagIds ?? [],
        new_tags: input.newTags ?? [],
      });
      return (data ?? []).map(mapTag);
    },
    onSuccess: (tags) => qc.setQueryData(["asset", id, "tags"], tags),
  });
}

export function useRemoveTags(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (tagIds: string[]) =>
      request(`/api/v1/assets/${id}/tags`, { method: "DELETE", body: { tag_ids: tagIds } }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["asset", id, "tags"] }),
  });
}

export function useTagSuggestions(query: string) {
  return useQuery<Tag[]>({
    queryKey: ["tags", "suggest", query],
    queryFn: async () => {
      const qs = query ? `?q=${encodeURIComponent(query)}` : "";
      const data = await api.get<Raw[]>(`/api/v1/tags${qs}`);
      return (data ?? []).map(mapTag);
    },
  });
}

// ── Comments ────────────────────────────────────────────────────────────────────

export function useAssetComments(id: string) {
  return useQuery<Comment[]>({
    queryKey: ["asset", id, "comments"],
    queryFn: async () => {
      const data = await api.get<Raw[]>(`/api/v1/assets/${id}/comments`);
      return (data ?? []).map(mapComment);
    },
  });
}

export function usePostComment(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { body: string; parentId?: string; isInternal: boolean }) =>
      api.post(`/api/v1/assets/${id}/comments`, {
        body: input.body,
        parent_id: input.parentId ?? null,
        is_internal: input.isInternal,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["asset", id, "comments"] }),
  });
}

export function useDeleteComment(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (commentId: string) => api.delete(`/api/v1/comments/${commentId}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["asset", id, "comments"] }),
  });
}

// ── Versions: restore ──────────────────────────────────────────────────────────

export function useRestoreVersion(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (versionNumber: number) =>
      api.post(`/api/v1/assets/${id}/versions/${versionNumber}/restore`, {}),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["asset", id] });
      qc.invalidateQueries({ queryKey: ["asset", id, "versions"] });
    },
  });
}

// ── Delete ──────────────────────────────────────────────────────────────────────

export function useDeleteAsset() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; permanent?: boolean }) =>
      api.delete(
        `/api/v1/assets/${input.id}${input.permanent ? "?permanent=true" : ""}`,
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["assets"] }),
  });
}

// ── Share links ─────────────────────────────────────────────────────────────────

export interface CreateShareInput {
  permissions: string[];
  password?: string;
  expiresAt?: string | null;
  maxDownloads?: number | null;
}

export function useCreateShareLink(assetId: string) {
  return useMutation({
    mutationFn: async (input: CreateShareInput) => {
      const data = await api.post<{ share_link: Raw; url: string }>(
        "/api/v1/share-links",
        {
          asset_id: assetId,
          permissions: input.permissions,
          password: input.password || undefined,
          expires_at: input.expiresAt || undefined,
          max_downloads: input.maxDownloads ?? undefined,
        },
      );
      return { link: mapShareLink(data.share_link) as ShareLink, url: data.url };
    },
  });
}

// ── Workflows ────────────────────────────────────────────────────────────────────

export function useWorkflowDefinitions() {
  return useQuery<WorkflowDefinition[]>({
    queryKey: ["workflow-definitions"],
    queryFn: async () => {
      const data = await api.get<Raw[]>("/api/v1/workflows/definitions");
      return (data ?? []).map(mapWorkflowDefinition);
    },
  });
}

export function useStartWorkflow(assetId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (definitionId: string) =>
      api.post(`/api/v1/assets/${assetId}/workflows`, {
        definition_id: definitionId,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["workflows"] }),
  });
}
