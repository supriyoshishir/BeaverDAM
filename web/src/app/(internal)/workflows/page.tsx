"use client";

import * as React from "react";
import Link from "next/link";
import { ChevronRight, Loader2, Settings2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Badge } from "@/components/ui/badge";
import { formatRelativeTime } from "@/lib/format";
import { useHasPermission } from "@/lib/auth";
import {
  useWorkflowInbox,
  useWorkflowDefinitions,
  useAllWorkflows,
} from "@/hooks/use-workflows";
import type { WorkflowDefinition, WorkflowInstance, WorkflowStatus } from "@/types";

export default function WorkflowsPage() {
  const [tab, setTab] = React.useState("inbox");
  const canManage = useHasPermission("workflow:manage");

  return (
    <div className="mx-auto max-w-5xl p-6">
      <div className="mb-4 flex items-center justify-between">
        <h1 className="font-heading text-2xl font-semibold tracking-tight">Workflows</h1>
        {canManage && (
          <Link href="/workflows/definitions">
            <Button variant="outline" size="sm">
              <Settings2 className="size-4" />
              Manage definitions
            </Button>
          </Link>
        )}
      </div>

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="inbox">My Inbox</TabsTrigger>
          <TabsTrigger value="all">All Workflows</TabsTrigger>
        </TabsList>
        <TabsContent value="inbox" className="pt-4">
          <InboxTab />
        </TabsContent>
        <TabsContent value="all" className="pt-4">
          <AllWorkflowsTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function InboxTab() {
  const inbox = useWorkflowInbox();
  const defs = useWorkflowDefinitions();
  const defById = new Map((defs.data ?? []).map((d) => [d.id, d]));

  if (inbox.isLoading) {
    return (
      <div className="flex justify-center py-12">
        <Loader2 className="size-5 animate-spin text-muted-foreground" />
      </div>
    );
  }
  if (!inbox.data || inbox.data.length === 0) {
    return (
      <p className="py-16 text-center text-sm text-muted-foreground">
        Your approval inbox is empty.
      </p>
    );
  }

  return (
    <ul className="flex flex-col divide-y divide-border rounded-xl border border-border">
      {inbox.data.map((inst) => (
        <InboxRow key={inst.id} instance={inst} def={defById.get(inst.definitionId)} />
      ))}
    </ul>
  );
}

function InboxRow({
  instance,
  def,
}: {
  instance: WorkflowInstance;
  def?: WorkflowDefinition;
}) {
  const stepName = def?.steps[instance.currentStep]?.name ?? `Step ${instance.currentStep + 1}`;
  return (
    <li>
      <Link
        href={`/workflows/${instance.id}`}
        className="flex items-center gap-3 p-3 hover:bg-muted/50"
      >
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium">{def?.name ?? "Workflow"}</p>
          <p className="text-xs text-muted-foreground">
            Current step: {stepName} · initiated by User{" "}
            {instance.initiatedBy.slice(0, 6)} · {formatRelativeTime(instance.createdAt)}
          </p>
        </div>
        <Badge variant="warning">Awaiting you</Badge>
        <ChevronRight className="size-4 text-muted-foreground" />
      </Link>
    </li>
  );
}

const STATUS_FILTERS: { value: string; label: string }[] = [
  { value: "", label: "All" },
  { value: "in_progress", label: "In progress" },
  { value: "approved", label: "Approved" },
  { value: "rejected", label: "Rejected" },
];

const STATUS_VARIANT: Partial<
  Record<WorkflowStatus, "warning" | "success" | "destructive">
> = {
  in_progress: "warning",
  approved: "success",
  rejected: "destructive",
};

function AllWorkflowsTab() {
  const [status, setStatus] = React.useState("");
  const all = useAllWorkflows(status);

  return (
    <div className="flex flex-col gap-3">
      <div className="flex gap-1">
        {STATUS_FILTERS.map((f) => (
          <Button
            key={f.value}
            variant={status === f.value ? "secondary" : "ghost"}
            size="sm"
            onClick={() => setStatus(f.value)}
          >
            {f.label}
          </Button>
        ))}
      </div>

      {all.isLoading ? (
        <div className="flex justify-center py-12">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      ) : !all.data || all.data.length === 0 ? (
        <p className="py-16 text-center text-sm text-muted-foreground">
          No workflows {status ? `with status “${status}”` : "yet"}.
        </p>
      ) : (
        <ul className="flex flex-col divide-y divide-border rounded-xl border border-border">
          {all.data.map(({ instance, definitionName }) => (
            <li key={instance.id}>
              <Link
                href={`/workflows/${instance.id}`}
                className="flex items-center gap-3 p-3 hover:bg-muted/50"
              >
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium">{definitionName || "Workflow"}</p>
                  <p className="text-xs text-muted-foreground">
                    Step {instance.currentStep + 1} · initiated by User{" "}
                    {instance.initiatedBy.slice(0, 6)} · {formatRelativeTime(instance.createdAt)}
                  </p>
                </div>
                <Badge variant={STATUS_VARIANT[instance.status] ?? "secondary"}>
                  {instance.status.replace("_", " ")}
                </Badge>
                <ChevronRight className="size-4 text-muted-foreground" />
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
