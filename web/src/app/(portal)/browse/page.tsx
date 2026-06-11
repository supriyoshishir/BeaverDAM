"use client";

import * as React from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { FolderOpen, Globe, Loader2 } from "lucide-react";

import { publicApi } from "@/lib/public-api";

interface PublicCollection {
  id: string;
  name: string;
  slug: string;
  description: string | null;
  asset_count: number;
}

interface BrowseData {
  tenant_name: string;
  collections: PublicCollection[];
}

function BrowseInner() {
  const t = useTranslations("portal");
  const params = useSearchParams();
  const tenant = params.get("tenant") ?? "";

  const [data, setData] = React.useState<BrowseData | null>(null);
  const [state, setState] = React.useState<"loading" | "ok" | "notfound" | "no-tenant">(
    tenant ? "loading" : "no-tenant",
  );

  React.useEffect(() => {
    if (!tenant) return;
    let active = true;
    (async () => {
      const res = await publicApi.get<BrowseData>(
        `/api/v1/public/collections?tenant=${encodeURIComponent(tenant)}`,
      );
      if (!active) return;
      if (res.ok && res.data) {
        setData(res.data);
        setState("ok");
      } else {
        setState("notfound");
      }
    })();
    return () => {
      active = false;
    };
  }, [tenant]);

  return (
    <div className="mx-auto max-w-5xl p-6">
      <div className="mb-6">
        <h1 className="font-heading text-2xl font-semibold tracking-tight">
          {data?.tenant_name ?? t("browseTitle")}
        </h1>
        <p className="text-sm text-muted-foreground">{t("browseSubtitle")}</p>
      </div>

      {state === "loading" && (
        <div className="flex justify-center py-20">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      )}

      {(state === "no-tenant" || state === "notfound") && (
        <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed border-border bg-muted/20 py-20 text-center">
          <div className="flex size-12 items-center justify-center rounded-full bg-muted">
            <Globe className="size-5 text-muted-foreground" />
          </div>
          <p className="text-sm font-medium">
            {state === "no-tenant" ? "No workspace specified" : "Workspace not found"}
          </p>
          <p className="max-w-sm text-sm text-muted-foreground">
            {state === "no-tenant"
              ? "Open this page with a workspace, e.g. /browse?tenant=acme."
              : "This workspace has no public collections, or the link is incorrect."}
          </p>
        </div>
      )}

      {state === "ok" && data && data.collections.length === 0 && (
        <p className="py-20 text-center text-sm text-muted-foreground">
          This workspace has no public collections yet.
        </p>
      )}

      {state === "ok" && data && data.collections.length > 0 && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {data.collections.map((c) => (
            <Link
              key={c.id}
              href={`/${c.slug}?tenant=${encodeURIComponent(tenant)}`}
              className="flex flex-col gap-2 rounded-xl border border-border p-4 transition-colors hover:bg-muted/50"
            >
              <div className="flex size-9 items-center justify-center rounded-lg bg-muted">
                <FolderOpen className="size-4 text-muted-foreground" />
              </div>
              <p className="font-medium">{c.name}</p>
              {c.description && (
                <p className="line-clamp-2 text-sm text-muted-foreground">{c.description}</p>
              )}
              <p className="mt-auto text-xs text-muted-foreground">
                {c.asset_count} {c.asset_count === 1 ? "item" : "items"}
              </p>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

export default function PortalBrowsePage() {
  return (
    <React.Suspense fallback={null}>
      <BrowseInner />
    </React.Suspense>
  );
}
