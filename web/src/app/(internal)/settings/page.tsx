"use client";

import * as React from "react";
import Link from "next/link";
import { Info, Loader2, ScrollText } from "lucide-react";
import { toast } from "sonner";

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Progress } from "@/components/ui/progress";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { RequirePermission } from "@/components/auth/require-permission";
import { formatBytes } from "@/lib/format";
import { useWorkflowDefinitions } from "@/hooks/use-workflows";
import { useTenantRecord, useTenantStats, useUpdateTenant } from "@/hooks/use-tenant";

export default function SettingsPage() {
  return (
    <RequirePermission perm="tenant:settings">
      <SettingsInner />
    </RequirePermission>
  );
}

function ReadOnlyNotice({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex items-start gap-2 rounded-lg border border-border bg-muted/30 p-2.5 text-xs text-muted-foreground">
      <Info className="mt-0.5 size-3.5 shrink-0" />
      <span>{children}</span>
    </div>
  );
}

function SettingsInner() {
  const tenant = useTenantRecord();
  const stats = useTenantStats();
  const defs = useWorkflowDefinitions();
  const update = useUpdateTenant();

  const [name, setName] = React.useState("");
  const loadedName = tenant.data?.name ?? "";
  const [prevLoaded, setPrevLoaded] = React.useState("");
  // Sync the input once the record loads, without an effect.
  if (loadedName !== prevLoaded) {
    setPrevLoaded(loadedName);
    setName(loadedName);
  }

  const settings = tenant.data?.settings ?? {};
  const aiTagging = settings.ai_tagging !== false; // default on
  const defaultWorkflowId = settings.default_workflow_id ?? "";

  function saveSettings(patch: Record<string, unknown>, msg: string) {
    update.mutate(
      { settings: { ...settings, ...patch } },
      { onSuccess: () => toast.success(msg), onError: (e) => toast.error(String(e)) },
    );
  }

  const usedPct =
    stats.data && stats.data.storageLimitBytes > 0
      ? Math.min(100, (stats.data.storageUsedBytes / stats.data.storageLimitBytes) * 100)
      : 0;

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-5 p-6">
      <h1 className="font-heading text-2xl font-semibold tracking-tight">Settings</h1>

      <Link
        href="/settings/audit-log"
        className="flex items-center gap-3 rounded-xl border border-border p-4 transition-colors hover:bg-muted/50"
      >
        <div className="flex size-9 items-center justify-center rounded-lg bg-muted">
          <ScrollText className="size-4 text-muted-foreground" />
        </div>
        <div className="flex-1">
          <p className="text-sm font-medium">Audit log</p>
          <p className="text-xs text-muted-foreground">
            Review activity across your workspace and export it as CSV.
          </p>
        </div>
        <span className="text-sm text-muted-foreground">View →</span>
      </Link>

      <Card>
        <CardHeader>
          <CardTitle>General</CardTitle>
          <CardDescription>Basic workspace information.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="t-name">Workspace name</Label>
            <Input
              id="t-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="t-slug">Slug</Label>
            <Input id="t-slug" value={tenant.data?.slug || "—"} readOnly />
          </div>
          <div className="flex justify-end">
            <Button
              disabled={update.isPending || name.trim() === "" || name === loadedName}
              onClick={() =>
                update.mutate(
                  { name: name.trim() },
                  {
                    onSuccess: () => toast.success("Workspace updated"),
                    onError: (e) => toast.error(String(e)),
                  },
                )
              }
            >
              {update.isPending && <Loader2 className="size-4 animate-spin" />}
              Save
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Storage</CardTitle>
          <CardDescription>Usage across your workspace.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-2">
          <Progress value={usedPct} />
          {stats.data ? (
            <p className="text-xs text-muted-foreground">
              {formatBytes(stats.data.storageUsedBytes)} of{" "}
              {formatBytes(stats.data.storageLimitBytes)} used ·{" "}
              {stats.data.assetCount} assets · {stats.data.memberCount} members
            </p>
          ) : (
            <p className="text-xs text-muted-foreground">Loading usage…</p>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>AI features</CardTitle>
          <CardDescription>Automatic AI tagging on upload.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-3">
          <label className="flex items-center gap-2 text-sm">
            <Checkbox
              checked={aiTagging}
              disabled={update.isPending || tenant.isLoading}
              onCheckedChange={(v) =>
                saveSettings({ ai_tagging: v === true }, "AI tagging updated")
              }
            />
            Auto-tag new uploads with AI
          </label>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Default workflow</CardTitle>
          <CardDescription>Auto-apply a workflow to new uploads.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-2">
          <select
            className="h-9 rounded-lg border border-input bg-background px-2 text-sm"
            value={defaultWorkflowId}
            disabled={update.isPending || tenant.isLoading}
            onChange={(e) =>
              saveSettings(
                { default_workflow_id: e.target.value || null },
                "Default workflow updated",
              )
            }
          >
            <option value="">None</option>
            {defs.data?.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name}
              </option>
            ))}
          </select>
          <ReadOnlyNotice>
            New uploads can be auto-routed into this workflow. Definitions are
            managed under Workflows → Manage definitions.
          </ReadOnlyNotice>
        </CardContent>
      </Card>

      <Card className="border-destructive/40">
        <CardHeader>
          <CardTitle className="text-destructive">Danger zone</CardTitle>
          <CardDescription>Irreversible actions.</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-3">
          <Button variant="destructive" disabled>
            Delete workspace
          </Button>
          <ReadOnlyNotice>
            Workspace deletion requires a dedicated, audited endpoint and is
            disabled here.
          </ReadOnlyNotice>
        </CardContent>
      </Card>
    </div>
  );
}
