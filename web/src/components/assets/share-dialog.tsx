"use client";

import * as React from "react";
import { Check, Copy, Loader2 } from "lucide-react";

import {
  Dialog,
  DialogBody,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useCreateShareLink } from "@/hooks/use-asset";

export function ShareDialog({
  open,
  onOpenChange,
  assetId,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  assetId: string;
}) {
  const create = useCreateShareLink(assetId);
  const [allowDownload, setAllowDownload] = React.useState(false);
  const [password, setPassword] = React.useState("");
  const [expiresAt, setExpiresAt] = React.useState("");
  const [maxDownloads, setMaxDownloads] = React.useState("");
  const [url, setUrl] = React.useState<string | null>(null);
  const [copied, setCopied] = React.useState(false);

  function reset() {
    setAllowDownload(false);
    setPassword("");
    setExpiresAt("");
    setMaxDownloads("");
    setUrl(null);
    setCopied(false);
    create.reset();
  }

  function submit() {
    create.mutate(
      {
        permissions: allowDownload ? ["view", "download"] : ["view"],
        password: password || undefined,
        expiresAt: expiresAt ? new Date(expiresAt).toISOString() : null,
        maxDownloads: maxDownloads ? Number(maxDownloads) : null,
      },
      { onSuccess: (res) => setUrl(res.url) },
    );
  }

  async function copy() {
    if (!url) return;
    await navigator.clipboard.writeText(url);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(v) => {
        if (!v) reset();
        onOpenChange(v);
      }}
    >
      <DialogHeader>
        <DialogTitle>Share asset</DialogTitle>
        <DialogDescription>Create a public link to this asset.</DialogDescription>
      </DialogHeader>

      {url ? (
        <DialogBody>
          <Label>Share link</Label>
          <div className="mt-1.5 flex gap-2">
            <Input readOnly value={url} className="font-mono text-xs" />
            <Button variant="outline" size="icon" onClick={copy} aria-label="Copy link">
              {copied ? <Check className="size-4 text-green-600" /> : <Copy className="size-4" />}
            </Button>
          </div>
        </DialogBody>
      ) : (
        <DialogBody className="flex flex-col gap-4">
          <label className="flex items-center gap-2 text-sm">
            <Checkbox checked={allowDownload} onCheckedChange={setAllowDownload} />
            Allow downloads (otherwise view-only)
          </label>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="share-pw">Password (optional)</Label>
            <Input
              id="share-pw"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="No password"
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="share-exp">Expires</Label>
              <Input
                id="share-exp"
                type="date"
                value={expiresAt}
                onChange={(e) => setExpiresAt(e.target.value)}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="share-max">Max downloads</Label>
              <Input
                id="share-max"
                type="number"
                min={1}
                value={maxDownloads}
                onChange={(e) => setMaxDownloads(e.target.value)}
                placeholder="Unlimited"
              />
            </div>
          </div>
          {create.isError && (
            <p className="text-xs text-destructive">Failed to create share link.</p>
          )}
        </DialogBody>
      )}

      <DialogFooter>
        {url ? (
          <Button onClick={() => onOpenChange(false)}>Done</Button>
        ) : (
          <>
            <Button variant="ghost" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button disabled={create.isPending} onClick={submit}>
              {create.isPending && <Loader2 className="size-4 animate-spin" />}
              Create link
            </Button>
          </>
        )}
      </DialogFooter>
    </Dialog>
  );
}
