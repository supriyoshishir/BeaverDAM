import type { Notification } from "@/types";

/** Map a notification to the in-app route for its resource (null = no target). */
export function notificationHref(n: Notification): string | null {
  if (!n.resourceId) return null;
  switch (n.resourceType) {
    case "asset":
      return `/assets/${n.resourceId}`;
    case "workflow":
      return `/workflows/${n.resourceId}`;
    case "collection":
      return `/collections/${n.resourceId}`;
    default:
      return null;
  }
}
