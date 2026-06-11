"use client";

import * as React from "react";
import Link from "next/link";
import { useParams, useSearchParams } from "next/navigation";
import { ArrowLeft, Download, FileQuestion, Loader2 } from "lucide-react";

import { publicApi } from "@/lib/public-api";

interface PortalAsset {
  id: string;
  filename: string;
  mime_type: string;
  thumbnail_url: string;
  download_url: string;
}

interface CollectionData {
  name: string;
  description: string | null;
  assets: PortalAsset[];
}

function CollectionInner() {
  const { collection } = useParams<{ collection: string }>();
  const params = useSearchParams();
  const tenant = params.get("tenant") ?? "";

  const [data, setData] = React.useState<CollectionData | null>(null);
  const [state, setState] = React.useState<"loading" | "ok" | "notfound">("loading");

  React.useEffect(() => {
    let active = true;
    (async () => {
      const res = await publicApi.get<CollectionData>(
        `/api/v1/public/collections/${encodeURIComponent(collection)}?tenant=${encodeURIComponent(tenant)}`,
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
  }, [collection, tenant]);

  return (
    <div className="mx-auto max-w-5xl p-6">
      <Link
        href={`/browse?tenant=${encodeURIComponent(tenant)}`}
        className="mb-4 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" />
        All collections
      </Link>

      {state === "loading" && (
        <div className="flex justify-center py-20">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      )}

      {state === "notfound" && (
        <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed border-border bg-muted/20 py-20 text-center">
          <FileQuestion className="size-6 text-muted-foreground" />
          <p className="text-sm font-medium">Collection not found</p>
          <p className="text-sm text-muted-foreground">
            It may be private or the link is incorrect.
          </p>
        </div>
      )}

      {state === "ok" && data && (
        <>
          <h1 className="font-heading text-2xl font-semibold tracking-tight">{data.name}</h1>
          {data.description && (
            <p className="mb-6 mt-1 text-sm text-muted-foreground">{data.description}</p>
          )}
          {data.assets.length === 0 ? (
            <p className="py-16 text-center text-sm text-muted-foreground">
              This collection has no public items.
            </p>
          ) : (
            <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
              {data.assets.map((a) => (
                <div key={a.id} className="group overflow-hidden rounded-xl border border-border">
                  <div className="aspect-square bg-muted">
                    {a.thumbnail_url ? (
                      // eslint-disable-next-line @next/next/no-img-element
                      <img
                        src={a.thumbnail_url}
                        alt={a.filename}
                        className="size-full object-cover"
                      />
                    ) : (
                      <div className="flex size-full items-center justify-center text-muted-foreground">
                        <FileQuestion className="size-6" />
                      </div>
                    )}
                  </div>
                  <div className="flex items-center justify-between gap-2 p-2">
                    <span className="truncate text-xs" title={a.filename}>
                      {a.filename}
                    </span>
                    {a.download_url && (
                      <a
                        href={a.download_url}
                        download
                        className="shrink-0 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                        aria-label={`Download ${a.filename}`}
                      >
                        <Download className="size-4" />
                      </a>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}

export default function PortalCollectionPage() {
  return (
    <React.Suspense fallback={null}>
      <CollectionInner />
    </React.Suspense>
  );
}
