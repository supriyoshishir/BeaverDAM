"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { Loader2 } from "lucide-react";

import { useAuthStatus } from "@/lib/auth";

/** Gates its children behind an authenticated session. */
export function RequireAuth({ children }: { children: React.ReactNode }) {
  const status = useAuthStatus();
  const router = useRouter();

  React.useEffect(() => {
    if (status === "unauthenticated") {
      router.replace("/login");
    }
  }, [status, router]);

  if (status === "authenticated") {
    return <>{children}</>;
  }

  // loading or (briefly) unauthenticated before the redirect lands
  return (
    <div className="flex h-screen items-center justify-center">
      <Loader2 className="size-6 animate-spin text-muted-foreground" />
    </div>
  );
}
