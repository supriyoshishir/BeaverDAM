"use client";

import { useQuery } from "@tanstack/react-query";

import { API_BASE, request } from "@/lib/api";
import { tokenStore } from "@/lib/token";
import { triggerDownload } from "@/lib/download";

export interface AuditEntry {
  id: string;
  user_id: string | null;
  action: string;
  resource_type: string;
  resource_id: string | null;
  ip_address: string | null;
  details: unknown;
  created_at: string;
}

export interface AuditFilters {
  action: string;
  resourceType: string;
}

export interface AuditPage {
  entries: AuditEntry[];
  nextCursor?: string;
  hasMore: boolean;
}

export function buildAuditQuery(
  filters: AuditFilters,
  cursor: string | null,
  limit: number,
): string {
  const p = new URLSearchParams();
  p.set("limit", String(limit));
  if (filters.action) p.set("action", filters.action);
  if (filters.resourceType) p.set("resource_type", filters.resourceType);
  if (cursor) p.set("cursor", cursor);
  return p.toString();
}

export function useAuditLog(filters: AuditFilters, cursor: string | null) {
  return useQuery<AuditPage>({
    queryKey: ["audit-log", filters, cursor],
    queryFn: async () => {
      const res = await request<AuditEntry[]>(
        `/api/v1/audit-log?${buildAuditQuery(filters, cursor, 50)}`,
      );
      return {
        entries: res.data ?? [],
        nextCursor: res.meta?.page?.next_cursor,
        hasMore: res.meta?.page?.has_more ?? false,
      };
    },
  });
}

/** Download the audit log as CSV with the current filters (authenticated fetch). */
export async function exportAuditCsv(filters: AuditFilters): Promise<void> {
  const p = new URLSearchParams();
  if (filters.action) p.set("action", filters.action);
  if (filters.resourceType) p.set("resource_type", filters.resourceType);
  const token = tokenStore.get();
  const res = await fetch(`${API_BASE}/api/v1/audit-log/export.csv?${p.toString()}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    credentials: "include",
  });
  if (!res.ok) throw new Error("Export failed");
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  triggerDownload(url, `audit-log-${new Date().toISOString().slice(0, 10)}.csv`);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
