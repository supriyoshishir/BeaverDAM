"use client";

import * as React from "react";
import { Lock } from "lucide-react";

import { useHasPermission } from "@/lib/auth";

/** Renders children only if the user holds `perm`; otherwise a no-access state. */
export function RequirePermission({
  perm,
  children,
  fallback,
}: {
  perm: string;
  children: React.ReactNode;
  fallback?: React.ReactNode;
}) {
  const allowed = useHasPermission(perm);
  if (allowed) return <>{children}</>;
  if (fallback) return <>{fallback}</>;

  return (
    <div className="flex flex-col items-center justify-center gap-3 py-24 text-center">
      <div className="flex size-12 items-center justify-center rounded-full bg-muted">
        <Lock className="size-5 text-muted-foreground" />
      </div>
      <div>
        <h2 className="font-heading text-base font-semibold">No access</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          You don&apos;t have permission to view this page.
        </p>
      </div>
    </div>
  );
}
