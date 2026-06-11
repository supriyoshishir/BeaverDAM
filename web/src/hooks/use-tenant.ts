"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "@/lib/api";

export interface TenantSettings {
  ai_tagging?: boolean;
  default_workflow_id?: string | null;
  [key: string]: unknown;
}

export interface Tenant {
  id: string;
  name: string;
  slug: string;
  plan: string;
  storageLimitBytes: number;
  storageUsedBytes: number;
  settings: TenantSettings;
}

export interface TenantStats {
  storageUsedBytes: number;
  storageLimitBytes: number;
  assetCount: number;
  memberCount: number;
}

type RawTenant = {
  id: string;
  name: string;
  slug: string;
  plan: string;
  storage_limit_bytes: number;
  storage_used_bytes: number;
  settings: TenantSettings | null;
};

export function useTenantRecord() {
  return useQuery<Tenant>({
    queryKey: ["tenant"],
    queryFn: async () => {
      const t = await api.get<RawTenant>("/api/v1/tenant");
      return {
        id: t.id,
        name: t.name,
        slug: t.slug,
        plan: t.plan,
        storageLimitBytes: t.storage_limit_bytes,
        storageUsedBytes: t.storage_used_bytes,
        settings: t.settings ?? {},
      };
    },
  });
}

export function useTenantStats() {
  return useQuery<TenantStats>({
    queryKey: ["tenant", "stats"],
    queryFn: async () => {
      const s = await api.get<{
        storage_used_bytes: number;
        storage_limit_bytes: number;
        asset_count: number;
        member_count: number;
      }>("/api/v1/tenant/stats");
      return {
        storageUsedBytes: s.storage_used_bytes,
        storageLimitBytes: s.storage_limit_bytes,
        assetCount: s.asset_count,
        memberCount: s.member_count,
      };
    },
  });
}

export function useUpdateTenant() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { name?: string; settings?: TenantSettings }) =>
      api.put("/api/v1/tenant", {
        name: input.name,
        settings: input.settings,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["tenant"] });
    },
  });
}
