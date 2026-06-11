"use client";

import * as React from "react";
import { useParams } from "next/navigation";
import { Clock, Download, Loader2, Lock, ShieldX } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { publicApi } from "@/lib/public-api";
import { mapAsset } from "@/lib/mappers";
import { triggerDownload } from "@/lib/download";
import { FileTypeIcon } from "@/components/assets/file-type-icon";
import type { Asset } from "@/types";

type Raw = Record<string, unknown>;
type Status = "loading" | "password" | "ready" | "expired" | "notfound" | "error";

interface SharedAsset {
  asset: Asset;
  viewUrl?: string;
  downloadUrl?: string;
}

function mapShared(raw: Raw): SharedAsset {
  return {
    asset: mapAsset((raw.asset as Raw) ?? {}),
    viewUrl: typeof raw.view_url === "string" ? raw.view_url : undefined,
    downloadUrl: typeof raw.download_url === "string" ? raw.download_url : undefined,
  };
}

export default function SharePage() {
  const { token } = useParams<{ token: string }>();
  const [status, setStatus] = React.useState<Status>("loading");
  const [assets, setAssets] = React.useState<SharedAsset[]>([]);
  const [password, setPassword] = React.useState("");
  const [pwError, setPwError] = React.useState<string | null>(null);
  const [verifying, setVerifying] = React.useState(false);

  const loadAssets = React.useCallback(
    async (pw?: string) => {
      const res = await publicApi.get<Raw[]>(
        `/s/${token}/assets`,
        pw ? { "X-Share-Password": pw } : undefined,
      );
      if (res.status === 200) {
        setAssets((res.data ?? []).map(mapShared));
        setStatus("ready");
        return true;
      }
      if (res.status === 401) {
        setStatus("password");
        return false;
      }
      if (res.status === 410) setStatus("expired");
      else if (res.status === 404) setStatus("notfound");
      else setStatus("error");
      return false;
    },
    [token],
  );

  React.useEffect(() => {
    (async () => {
      const meta = await publicApi.get<{ needs_password?: boolean }>(`/s/${token}`);
      if (meta.status === 410) return setStatus("expired");
      if (meta.status === 404) return setStatus("notfound");
      if (meta.status === 401 || meta.data?.needs_password) return setStatus("password");
      if (meta.status === 200) {
        await loadAssets();
        return;
      }
      setStatus("error");
    })();
  }, [token, loadAssets]);

  async function submitPassword(e: React.FormEvent) {
    e.preventDefault();
    setPwError(null);
    setVerifying(true);
    const verify = await publicApi.post(`/s/${token}/verify`, { password });
    if (verify.status === 200) {
      await loadAssets(password);
    } else if (verify.status === 401) {
      setPwError("Incorrect password.");
    } else if (verify.status === 410) {
      setStatus("expired");
    } else {
      setPwError("Something went wrong.");
    }
    setVerifying(false);
  }

  return (
    <div className="flex min-h-screen flex-col bg-muted/30">
      <header className="flex h-14 items-center gap-2 border-b border-border bg-background px-6">
        <div className="flex size-7 items-center justify-center rounded-lg bg-primary text-primary-foreground font-heading text-sm font-bold">
          B
        </div>
        <span className="font-heading text-base font-semibold">BeaverDAM</span>
      </header>

      <main className="flex flex-1 items-start justify-center p-6">
        {status === "loading" && (
          <div className="flex items-center py-24">
            <Loader2 className="size-6 animate-spin text-muted-foreground" />
          </div>
        )}

        {status === "notfound" && (
          <CenterCard
            icon={<ShieldX className="size-6 text-muted-foreground" />}
            title="Link not found"
            body="This share link is invalid or has been revoked."
          />
        )}
        {status === "expired" && (
          <CenterCard
            icon={<Clock className="size-6 text-muted-foreground" />}
            title="Link expired"
            body="This share link is no longer available."
          />
        )}
        {status === "error" && (
          <CenterCard
            icon={<ShieldX className="size-6 text-muted-foreground" />}
            title="Something went wrong"
            body="Please try again later."
          />
        )}

        {status === "password" && (
          <div className="mt-12 w-full max-w-sm rounded-xl border border-border bg-card p-6 shadow-sm">
            <div className="mb-3 flex size-10 items-center justify-center rounded-full bg-primary/10">
              <Lock className="size-5 text-primary" />
            </div>
            <h1 className="font-heading text-lg font-semibold">Password required</h1>
            <p className="mt-1 text-sm text-muted-foreground">
              This shared content is protected.
            </p>
            <form onSubmit={submitPassword} className="mt-4 flex flex-col gap-3">
              <div className="flex flex-col gap-1.5">
                <Label htmlFor="pw">Password</Label>
                <Input
                  id="pw"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoFocus
                />
                {pwError && <p className="text-xs text-destructive">{pwError}</p>}
              </div>
              <Button type="submit" disabled={verifying || !password}>
                {verifying && <Loader2 className="size-4 animate-spin" />}
                Unlock
              </Button>
            </form>
          </div>
        )}

        {status === "ready" && (
          <div className="w-full max-w-5xl">
            <h1 className="mb-4 font-heading text-xl font-semibold">Shared with you</h1>
            {assets.length === 0 ? (
              <p className="text-sm text-muted-foreground">Nothing to show.</p>
            ) : (
              <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                {assets.map((s) => (
                  <SharedAssetCard key={s.asset.id} shared={s} />
                ))}
              </div>
            )}
          </div>
        )}
      </main>

      <footer className="border-t border-border py-4 text-center text-xs text-muted-foreground">
        Powered by BeaverDAM
      </footer>
    </div>
  );
}

function SharedAssetCard({ shared }: { shared: SharedAsset }) {
  const { asset, viewUrl, downloadUrl } = shared;
  return (
    <div className="flex flex-col overflow-hidden rounded-xl border border-border bg-card">
      <div className="flex aspect-square items-center justify-center bg-muted">
        {viewUrl && asset.mimeType.startsWith("image/") ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={viewUrl} alt={asset.filename} className="size-full object-cover" />
        ) : (
          <FileTypeIcon mimeType={asset.mimeType} className="size-8 text-muted-foreground/60" />
        )}
      </div>
      <div className="flex items-center justify-between gap-2 p-2">
        <span className="truncate text-xs">{asset.filename}</span>
        {downloadUrl && (
          <button
            onClick={() => triggerDownload(downloadUrl, asset.filename)}
            title="Download"
            aria-label="Download"
            className="shrink-0 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
          >
            <Download className="size-4" />
          </button>
        )}
      </div>
    </div>
  );
}

function CenterCard({
  icon,
  title,
  body,
}: {
  icon: React.ReactNode;
  title: string;
  body: string;
}) {
  return (
    <div className="mt-16 flex max-w-sm flex-col items-center gap-3 text-center">
      <div className="flex size-12 items-center justify-center rounded-full bg-muted">
        {icon}
      </div>
      <h1 className="font-heading text-lg font-semibold">{title}</h1>
      <p className="text-sm text-muted-foreground">{body}</p>
    </div>
  );
}
