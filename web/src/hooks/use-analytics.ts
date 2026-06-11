"use client";

import { useQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";

export type Period = "30d" | "90d" | "1y";

export interface AnalyticsOverview {
  total_assets: number;
  total_storage_bytes: number;
  total_collections: number;
  total_users: number;
  total_downloads_30d: number;
  total_uploads_30d: number;
}
export interface UploadPoint {
  date: string;
  count: number;
}
export interface StoragePoint {
  date: string;
  bytes: number;
}
export interface TypeCount {
  type: string;
  count: number;
}
export interface TopAsset {
  asset_id: string;
  filename: string;
  mime_type: string;
  downloads: number;
}
export interface UserActivity {
  user_id: string;
  uploads: number;
  downloads: number;
}

export function useAnalyticsOverview() {
  return useQuery({
    queryKey: ["analytics", "overview"],
    queryFn: () => api.get<AnalyticsOverview>("/api/v1/analytics/overview"),
  });
}

export function useUploadsSeries(period: Period) {
  return useQuery({
    queryKey: ["analytics", "uploads", period],
    queryFn: () =>
      api.get<{ points: UploadPoint[] }>(`/api/v1/analytics/uploads?period=${period}`),
  });
}

export function useStorageSeries(period: Period) {
  return useQuery({
    queryKey: ["analytics", "storage", period],
    queryFn: () =>
      api.get<{ points: StoragePoint[] }>(`/api/v1/analytics/storage?period=${period}`),
  });
}

export function useAssetTypes() {
  return useQuery({
    queryKey: ["analytics", "asset-types"],
    queryFn: () => api.get<{ types: TypeCount[] }>("/api/v1/analytics/asset-types"),
  });
}

export function useTopAssets(period: Period, limit = 10) {
  return useQuery({
    queryKey: ["analytics", "top-assets", period, limit],
    queryFn: () =>
      api.get<{ assets: TopAsset[] }>(
        `/api/v1/analytics/top-assets?period=${period}&limit=${limit}`,
      ),
  });
}

export function useUserActivity(period: Period) {
  return useQuery({
    queryKey: ["analytics", "user-activity", period],
    queryFn: () =>
      api.get<{ users: UserActivity[] }>(
        `/api/v1/analytics/user-activity?period=${period}`,
      ),
  });
}
