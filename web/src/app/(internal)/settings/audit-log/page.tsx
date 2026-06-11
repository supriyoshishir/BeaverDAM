"use client";

import * as React from "react";
import Link from "next/link";
import { ArrowLeft, Download, Loader2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { RequirePermission } from "@/components/auth/require-permission";
import { formatRelativeTime } from "@/lib/format";
import {
  exportAuditCsv,
  useAuditLog,
  type AuditEntry,
  type AuditFilters,
} from "@/hooks/use-audit-log";

const ACTION_OPTIONS = [
  { value: "", label: "All actions" },
  { value: "asset.uploaded", label: "Asset uploaded" },
  { value: "asset.deleted", label: "Asset deleted" },
  { value: "share.accessed", label: "Share accessed" },
];
const RESOURCE_OPTIONS = [
  { value: "", label: "All resources" },
  { value: "asset", label: "Asset" },
  { value: "collection", label: "Collection" },
];

function actionVariant(action: string): "success" | "secondary" | "destructive" | "default" {
  if (/\.(deleted|removed|revoked)$/.test(action)) return "destructive";
  if (/\.(created|uploaded|invited|added)$/.test(action)) return "success";
  if (/\.(accessed|viewed|downloaded)$/.test(action)) return "secondary";
  return "default";
}

export default function AuditLogPage() {
  return (
    <RequirePermission perm="tenant:settings">
      <AuditLogInner />
    </RequirePermission>
  );
}

function AuditLogInner() {
  const [filters, setFilters] = React.useState<AuditFilters>({
    action: "",
    resourceType: "",
  });
  const [cursor, setCursor] = React.useState<string | null>(null);
  const [stack, setStack] = React.useState<string[]>([]);
  const [exporting, setExporting] = React.useState(false);

  const { data, isLoading, isError } = useAuditLog(filters, cursor);

  function setFilter(patch: Partial<AuditFilters>) {
    setFilters((f) => ({ ...f, ...patch }));
    setCursor(null);
    setStack([]);
  }
  function next() {
    if (!data?.nextCursor) return;
    setStack((s) => [...s, cursor ?? ""]);
    setCursor(data.nextCursor);
  }
  function prev() {
    setStack((s) => {
      const copy = [...s];
      const prevCursor = copy.pop();
      setCursor(prevCursor && prevCursor !== "" ? prevCursor : null);
      return copy;
    });
  }

  async function onExport() {
    setExporting(true);
    try {
      await exportAuditCsv(filters);
    } finally {
      setExporting(false);
    }
  }

  return (
    <div className="mx-auto max-w-5xl p-6">
      <div className="mb-4 flex items-center gap-2">
        <Link href="/settings">
          <Button variant="ghost" size="icon" aria-label="Back">
            <ArrowLeft className="size-4" />
          </Button>
        </Link>
        <h1 className="flex-1 font-heading text-2xl font-semibold tracking-tight">
          Audit log
        </h1>
        <Button variant="outline" size="sm" onClick={onExport} disabled={exporting}>
          {exporting ? <Loader2 className="size-4 animate-spin" /> : <Download className="size-4" />}
          Export CSV
        </Button>
      </div>

      {/* Filters */}
      <div className="mb-4 flex flex-wrap gap-2">
        <select
          value={filters.action}
          onChange={(e) => setFilter({ action: e.target.value })}
          className="h-9 rounded-lg border border-input bg-background px-2 text-sm"
        >
          {ACTION_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
        <select
          value={filters.resourceType}
          onChange={(e) => setFilter({ resourceType: e.target.value })}
          className="h-9 rounded-lg border border-input bg-background px-2 text-sm"
        >
          {RESOURCE_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      </div>

      {isLoading ? (
        <div className="flex flex-col gap-2 rounded-xl border border-border p-3">
          {Array.from({ length: 8 }).map((_, i) => (
            <div key={i} className="h-9 animate-pulse rounded bg-muted" />
          ))}
        </div>
      ) : isError ? (
        <p className="py-16 text-center text-sm text-destructive">
          Failed to load the audit log.
        </p>
      ) : !data || data.entries.length === 0 ? (
        <p className="py-16 text-center text-sm text-muted-foreground">
          No audit events match these filters.
        </p>
      ) : (
        <div className="overflow-hidden rounded-xl border border-border">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-xs text-muted-foreground">
                <th className="p-3 font-medium">Time</th>
                <th className="p-3 font-medium">User</th>
                <th className="p-3 font-medium">Action</th>
                <th className="p-3 font-medium">Resource</th>
                <th className="p-3 font-medium">IP</th>
                <th className="p-3 font-medium">Details</th>
              </tr>
            </thead>
            <tbody>
              {data.entries.map((e) => (
                <AuditRow key={e.id} entry={e} />
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Pagination */}
      {(stack.length > 0 || data?.hasMore) && (
        <div className="mt-4 flex justify-between">
          <Button variant="ghost" size="sm" disabled={stack.length === 0} onClick={prev}>
            Previous
          </Button>
          <Button variant="ghost" size="sm" disabled={!data?.hasMore} onClick={next}>
            Next
          </Button>
        </div>
      )}
    </div>
  );
}

function AuditRow({ entry }: { entry: AuditEntry }) {
  const [open, setOpen] = React.useState(false);
  const hasDetails =
    entry.details != null && JSON.stringify(entry.details) !== "{}";

  return (
    <>
      <tr className="border-b border-border last:border-0">
        <td className="whitespace-nowrap p-3 text-muted-foreground">
          {formatRelativeTime(entry.created_at)}
        </td>
        <td className="p-3">{entry.user_id ? `User ${entry.user_id.slice(0, 6)}` : "System"}</td>
        <td className="p-3">
          <Badge variant={actionVariant(entry.action)}>{entry.action}</Badge>
        </td>
        <td className="p-3 text-muted-foreground">{entry.resource_type}</td>
        <td className="p-3 text-muted-foreground">{entry.ip_address ?? "—"}</td>
        <td className="p-3">
          {hasDetails ? (
            <button onClick={() => setOpen((v) => !v)} className="text-xs text-primary hover:underline">
              {open ? "Hide" : "View"}
            </button>
          ) : (
            <span className="text-xs text-muted-foreground">—</span>
          )}
        </td>
      </tr>
      {open && hasDetails && (
        <tr className="border-b border-border bg-muted/30 last:border-0">
          <td colSpan={6} className="p-3">
            <pre className="overflow-x-auto rounded-md bg-background p-2 text-xs">
              {JSON.stringify(entry.details, null, 2)}
            </pre>
          </td>
        </tr>
      )}
    </>
  );
}
