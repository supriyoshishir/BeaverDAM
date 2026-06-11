"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, request } from "@/lib/api";
import { mapNotification } from "@/lib/mappers";
import type { Notification } from "@/types";

type Raw = Record<string, unknown>;

interface NotificationsResult {
  items: Notification[];
  unreadCount: number;
}

/** Compact list for the top-bar dropdown. */
export function useNotifications() {
  return useQuery<NotificationsResult>({
    queryKey: ["notifications"],
    queryFn: async () => {
      const res = await request<Raw[]>("/api/v1/notifications?limit=8");
      return {
        items: (res.data ?? []).map(mapNotification),
        unreadCount: res.meta?.unread_count ?? 0,
      };
    },
    refetchInterval: 60_000,
  });
}

export interface NotificationPage {
  items: Notification[];
  unreadCount: number;
  hasMore: boolean;
}

/** Full paginated list for the /notifications page. */
export function useNotificationList(unreadOnly: boolean, offset: number, limit = 25) {
  return useQuery<NotificationPage>({
    queryKey: ["notifications", "list", { unreadOnly, offset, limit }],
    queryFn: async () => {
      const params = new URLSearchParams({
        limit: String(limit),
        offset: String(offset),
      });
      if (unreadOnly) params.set("unread", "true");
      const res = await request<Raw[]>(`/api/v1/notifications?${params.toString()}`);
      return {
        items: (res.data ?? []).map(mapNotification),
        unreadCount: res.meta?.unread_count ?? 0,
        hasMore: res.meta?.page?.has_more ?? false,
      };
    },
  });
}

export function useMarkNotificationRead() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.put(`/api/v1/notifications/${id}/read`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["notifications"] }),
  });
}

export function useMarkAllNotificationsRead() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => api.put("/api/v1/notifications/read-all"),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["notifications"] }),
  });
}
