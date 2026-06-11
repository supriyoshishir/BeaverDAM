"use client";

import * as React from "react";
import Link from "next/link";
import { ArrowDown, ArrowLeft, ArrowUp, Loader2, Plus, Trash2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { RequirePermission } from "@/components/auth/require-permission";
import {
  useCreateWorkflowDefinition,
  useWorkflowDefinitions,
} from "@/hooks/use-workflows";
import type { WorkflowStepDef } from "@/types";

const ROLE_OPTIONS = ["owner", "admin", "editor", "viewer", "external_viewer"];

function emptyStep(): WorkflowStepDef {
  return {
    name: "",
    type: "approval",
    assignee_role: "admin",
    required_approvals: 1,
    auto_advance: true,
  };
}

export default function DefinitionsPage() {
  return (
    <RequirePermission perm="workflow:manage">
      <DefinitionsInner />
    </RequirePermission>
  );
}

function DefinitionsInner() {
  const defs = useWorkflowDefinitions();
  const create = useCreateWorkflowDefinition();

  const [building, setBuilding] = React.useState(false);
  const [name, setName] = React.useState("");
  const [description, setDescription] = React.useState("");
  const [steps, setSteps] = React.useState<WorkflowStepDef[]>([emptyStep()]);

  function reset() {
    setName("");
    setDescription("");
    setSteps([emptyStep()]);
    setBuilding(false);
  }

  function patchStep(i: number, patch: Partial<WorkflowStepDef>) {
    setSteps((s) => s.map((st, idx) => (idx === i ? { ...st, ...patch } : st)));
  }
  function move(i: number, dir: -1 | 1) {
    setSteps((s) => {
      const j = i + dir;
      if (j < 0 || j >= s.length) return s;
      const next = [...s];
      [next[i], next[j]] = [next[j], next[i]];
      return next;
    });
  }

  const valid = name.trim() && steps.length > 0 && steps.every((s) => s.name.trim());

  function save() {
    if (!valid) return;
    create.mutate(
      { name: name.trim(), description, steps },
      { onSuccess: reset },
    );
  }

  return (
    <div className="mx-auto max-w-3xl p-6">
      <div className="mb-4 flex items-center gap-2">
        <Link href="/workflows">
          <Button variant="ghost" size="icon" aria-label="Back">
            <ArrowLeft className="size-4" />
          </Button>
        </Link>
        <h1 className="flex-1 font-heading text-2xl font-semibold tracking-tight">
          Workflow definitions
        </h1>
        {!building && (
          <Button onClick={() => setBuilding(true)}>
            <Plus className="size-4" />
            New definition
          </Button>
        )}
      </div>

      {building && (
        <div className="mb-6 flex flex-col gap-4 rounded-xl border border-border p-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="wf-name">Name</Label>
            <Input
              id="wf-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Standard approval"
            />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="wf-desc">Description</Label>
            <Textarea
              id="wf-desc"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Optional"
            />
          </div>

          <div className="flex flex-col gap-2">
            <Label>Steps</Label>
            {steps.map((step, i) => (
              <div key={i} className="flex flex-col gap-2 rounded-lg border border-border p-3">
                <div className="flex items-center gap-2">
                  <span className="flex size-6 items-center justify-center rounded-full bg-muted text-xs font-medium">
                    {i + 1}
                  </span>
                  <Input
                    value={step.name}
                    onChange={(e) => patchStep(i, { name: e.target.value })}
                    placeholder="Step name (e.g. Manager Review)"
                    className="flex-1"
                  />
                  <Button variant="ghost" size="icon" onClick={() => move(i, -1)} disabled={i === 0} aria-label="Move up">
                    <ArrowUp className="size-4" />
                  </Button>
                  <Button variant="ghost" size="icon" onClick={() => move(i, 1)} disabled={i === steps.length - 1} aria-label="Move down">
                    <ArrowDown className="size-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="text-destructive"
                    onClick={() => setSteps((s) => s.filter((_, idx) => idx !== i))}
                    disabled={steps.length === 1}
                    aria-label="Remove step"
                  >
                    <Trash2 className="size-4" />
                  </Button>
                </div>
                <div className="flex flex-wrap gap-3 pl-8">
                  <label className="flex items-center gap-1.5 text-xs text-muted-foreground">
                    Assignee role
                    <select
                      value={step.assignee_role ?? ""}
                      onChange={(e) => patchStep(i, { assignee_role: e.target.value })}
                      className="h-8 rounded-md border border-input bg-background px-2 text-sm"
                    >
                      {ROLE_OPTIONS.map((r) => (
                        <option key={r} value={r}>
                          {r}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label className="flex items-center gap-1.5 text-xs text-muted-foreground">
                    Required approvals
                    <Input
                      type="number"
                      min={1}
                      value={step.required_approvals}
                      onChange={(e) =>
                        patchStep(i, { required_approvals: Math.max(1, Number(e.target.value)) })
                      }
                      className="h-8 w-16"
                    />
                  </label>
                </div>
              </div>
            ))}
            <Button
              variant="outline"
              size="sm"
              onClick={() => setSteps((s) => [...s, emptyStep()])}
            >
              <Plus className="size-4" /> Add step
            </Button>
            <p className="text-[11px] text-muted-foreground">
              Assigning specific users (instead of a role) needs a members endpoint — role-based assignment is available now.
            </p>
          </div>

          {create.isError && (
            <p className="text-xs text-destructive">Failed to save definition.</p>
          )}
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={reset}>
              Cancel
            </Button>
            <Button disabled={!valid || create.isPending} onClick={save}>
              {create.isPending && <Loader2 className="size-4 animate-spin" />}
              Save definition
            </Button>
          </div>
        </div>
      )}

      {/* Existing definitions */}
      {defs.isLoading ? (
        <div className="flex justify-center py-12">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      ) : !defs.data || defs.data.length === 0 ? (
        <p className="py-12 text-center text-sm text-muted-foreground">
          No workflow definitions yet.
        </p>
      ) : (
        <ul className="flex flex-col divide-y divide-border rounded-xl border border-border">
          {defs.data.map((d) => (
            <li key={d.id} className="p-3">
              <p className="text-sm font-medium">{d.name}</p>
              <p className="text-xs text-muted-foreground">
                {d.steps.length} step{d.steps.length === 1 ? "" : "s"}:{" "}
                {d.steps.map((s) => s.name).join(" → ")}
              </p>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
