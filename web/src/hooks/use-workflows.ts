"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "@/lib/api";
import {
  mapWorkflowAction,
  mapWorkflowDefinition,
  mapWorkflowInstance,
} from "@/lib/mappers";
import type {
  WorkflowAction,
  WorkflowActionType,
  WorkflowDefinition,
  WorkflowInstance,
  WorkflowStepDef,
} from "@/types";

type Raw = Record<string, unknown>;

export function useWorkflowInbox() {
  return useQuery<WorkflowInstance[]>({
    queryKey: ["workflows", "inbox"],
    queryFn: async () => {
      const data = await api.get<Raw[]>("/api/v1/workflows/inbox");
      return (data ?? []).map(mapWorkflowInstance);
    },
  });
}

export interface WorkflowListItem {
  instance: WorkflowInstance;
  definitionName: string;
}

export function useAllWorkflows(status?: string) {
  return useQuery<WorkflowListItem[]>({
    queryKey: ["workflows", "all", status ?? ""],
    queryFn: async () => {
      const qs = status ? `?status=${encodeURIComponent(status)}` : "";
      const data = await api.get<{ instance: Raw; definition_name: string }[]>(
        `/api/v1/workflows${qs}`,
      );
      return (data ?? []).map((row) => ({
        instance: mapWorkflowInstance(row.instance),
        definitionName: row.definition_name,
      }));
    },
  });
}

export interface WorkflowInstanceDetail {
  instance: WorkflowInstance;
  definition: WorkflowDefinition;
  actions: WorkflowAction[];
}

export function useWorkflowInstance(id: string) {
  return useQuery<WorkflowInstanceDetail>({
    queryKey: ["workflow", id],
    queryFn: async () => {
      const raw = await api.get<{
        instance: Raw;
        definition: Raw;
        actions: Raw[] | null;
      }>(`/api/v1/workflows/${id}`);
      return {
        instance: mapWorkflowInstance(raw.instance),
        definition: mapWorkflowDefinition(raw.definition),
        actions: (raw.actions ?? []).map(mapWorkflowAction),
      };
    },
  });
}

export function useWorkflowAction(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { action: WorkflowActionType; comment?: string }) =>
      api.post(`/api/v1/workflows/${id}/action`, {
        action: input.action,
        comment: input.comment ?? null,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["workflow", id] });
      qc.invalidateQueries({ queryKey: ["workflows"] });
    },
  });
}

export function useWorkflowDefinitions() {
  return useQuery<WorkflowDefinition[]>({
    queryKey: ["workflow-definitions"],
    queryFn: async () => {
      const data = await api.get<Raw[]>("/api/v1/workflows/definitions");
      return (data ?? []).map(mapWorkflowDefinition);
    },
  });
}

export function useCreateWorkflowDefinition() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: {
      name: string;
      description?: string;
      steps: WorkflowStepDef[];
    }) =>
      api.post("/api/v1/workflows/definitions", {
        name: input.name,
        description: input.description || null,
        steps: input.steps,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["workflow-definitions"] }),
  });
}
