"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { Bell, Check, Loader2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { formatRelativeTime } from "@/lib/format";
import { notificationHref } from "@/lib/notification-link";
import {
  useMarkAllNotificationsRead,
  useMarkNotificationRead,
  useNotificationList,
} from "@/hooks/use-notifications";

const PAGE = 25;

export default function NotificationsPage() {
  const router = useRouter();
  const [unreadOnly, setUnreadOnly] = React.useState(false);
  const [offset, setOffset] = React.useState(0);

  const list = useNotificationList(unreadOnly, offset, PAGE);
  const markRead = useMarkNotificationRead();
  const markAll = useMarkAllNotificationsRead();

  function setFilter(v: boolean) {
    setUnreadOnly(v);
    setOffset(0);
  }

  return (
    <div className="mx-auto max-w-3xl p-6">
      <div className="mb-4 flex items-center justify-between">
        <h1 className="font-heading text-2xl font-semibold tracking-tight">
          Notifications
        </h1>
        <Button variant="outline" size="sm" onClick={() => markAll.mutate()}>
          <Check className="size-4" />
          Mark all read
        </Button>
      </div>

      <div className="mb-4 flex gap-1">
        {[
          { v: false, label: "All" },
          { v: true, label: "Unread" },
        ].map((f) => (
          <button
            key={f.label}
            onClick={() => setFilter(f.v)}
            className={cn(
              "rounded-lg px-3 py-1.5 text-sm transition-colors",
              unreadOnly === f.v
                ? "bg-muted font-medium text-foreground"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            {f.label}
          </button>
        ))}
      </div>

      {list.isLoading ? (
        <div className="flex justify-center py-12">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      ) : !list.data || list.data.items.length === 0 ? (
        <div className="flex flex-col items-center gap-2 py-16 text-center text-sm text-muted-foreground">
          <Bell className="size-6" />
          {unreadOnly ? "No unread notifications." : "No notifications yet."}
        </div>
      ) : (
        <ul className="flex flex-col divide-y divide-border rounded-xl border border-border">
          {list.data.items.map((n) => {
            const href = notificationHref(n);
            return (
              <li key={n.id}>
                <button
                  onClick={() => {
                    if (!n.isRead) markRead.mutate(n.id);
                    if (href) router.push(href);
                  }}
                  className="flex w-full items-start gap-3 p-3 text-left hover:bg-muted/50"
                >
                  <span
                    className={cn(
                      "mt-1.5 size-2 shrink-0 rounded-full",
                      n.isRead ? "bg-transparent" : "bg-primary",
                    )}
                  />
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium">{n.title}</p>
                    {n.body && (
                      <p className="text-sm text-muted-foreground">{n.body}</p>
                    )}
                    <p className="mt-0.5 text-xs text-muted-foreground">
                      {formatRelativeTime(n.createdAt)}
                    </p>
                  </div>
                </button>
              </li>
            );
          })}
        </ul>
      )}

      {/* Offset pagination */}
      {(offset > 0 || list.data?.hasMore) && (
        <div className="mt-4 flex justify-between">
          <Button
            variant="ghost"
            size="sm"
            disabled={offset === 0}
            onClick={() => setOffset((o) => Math.max(0, o - PAGE))}
          >
            Previous
          </Button>
          <Button
            variant="ghost"
            size="sm"
            disabled={!list.data?.hasMore}
            onClick={() => setOffset((o) => o + PAGE)}
          >
            Next
          </Button>
        </div>
      )}
    </div>
  );
}
