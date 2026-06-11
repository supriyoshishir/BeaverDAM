"use client";

import * as React from "react";
import {
  MutationCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";
import { Toaster, toast } from "sonner";

import { ApiError } from "@/lib/api";
import { useAuthStore } from "@/lib/auth";

export function Providers({ children }: { children: React.ReactNode }) {
  const [queryClient] = React.useState(
    () =>
      new QueryClient({
        // Surface mutation failures as toasts globally (a 401 is handled by the
        // API client's refresh/redirect, so skip those).
        mutationCache: new MutationCache({
          onError: (error) => {
            if (error instanceof ApiError && error.status === 401) return;
            const message =
              error instanceof Error ? error.message : "Something went wrong";
            toast.error(message);
          },
        }),
        defaultOptions: {
          queries: {
            staleTime: 30_000,
            retry: 1,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );

  // Restore the session from the refresh cookie once on first mount.
  React.useEffect(() => {
    void useAuthStore.getState().bootstrap();
  }, []);

  // Development-only accessibility auditing: logs WCAG violations to the console.
  React.useEffect(() => {
    if (process.env.NODE_ENV === "production") return;
    void (async () => {
      const [axe, ReactDOM] = await Promise.all([
        import("@axe-core/react"),
        import("react-dom"),
      ]);
      axe.default(React, ReactDOM, 1000);
    })();
  }, []);

  return (
    <QueryClientProvider client={queryClient}>
      {children}
      <Toaster position="bottom-right" richColors closeButton />
    </QueryClientProvider>
  );
}
