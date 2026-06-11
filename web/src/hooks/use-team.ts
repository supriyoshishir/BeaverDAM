"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "@/lib/api";

export interface Member {
  userId: string;
  email: string;
  displayName: string;
  roleId: string;
  roleName: string;
  isActive: boolean;
  joinedAt: string;
}

export interface Role {
  id: string;
  name: string;
  description: string | null;
  isSystem: boolean;
  permissions: string[];
  memberCount: number;
}

type RawMember = {
  user_id: string;
  email: string;
  display_name: string;
  role_id: string;
  role_name: string;
  is_active: boolean;
  joined_at: string;
};

type RawRole = {
  id: string;
  name: string;
  description: string | null;
  is_system: boolean;
  permissions: string[] | null;
  member_count: number;
};

const mapMember = (m: RawMember): Member => ({
  userId: m.user_id,
  email: m.email,
  displayName: m.display_name,
  roleId: m.role_id,
  roleName: m.role_name,
  isActive: m.is_active,
  joinedAt: m.joined_at,
});

const mapRole = (r: RawRole): Role => ({
  id: r.id,
  name: r.name,
  description: r.description,
  isSystem: r.is_system,
  permissions: r.permissions ?? [],
  memberCount: r.member_count,
});

export function useMembers() {
  return useQuery<Member[]>({
    queryKey: ["team", "members"],
    queryFn: async () => {
      const data = await api.get<RawMember[]>("/api/v1/users");
      return (data ?? []).map(mapMember);
    },
  });
}

export function useRoles() {
  return useQuery<Role[]>({
    queryKey: ["team", "roles"],
    queryFn: async () => {
      const data = await api.get<RawRole[]>("/api/v1/roles");
      return (data ?? []).map(mapRole);
    },
  });
}

export function useInviteMember() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { email: string; displayName?: string; roleName: string }) =>
      api.post("/api/v1/users/invite", {
        email: input.email,
        display_name: input.displayName ?? "",
        role_name: input.roleName,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["team", "members"] }),
  });
}

export function useChangeMemberRole() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { userId: string; roleId: string }) =>
      api.put(`/api/v1/users/${input.userId}/role`, { role_id: input.roleId }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["team", "members"] }),
  });
}

export function useRemoveMember() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (userId: string) => api.delete(`/api/v1/users/${userId}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["team", "members"] }),
  });
}

export function useCreateRole() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { name: string; description?: string; permissions: string[] }) =>
      api.post("/api/v1/roles", {
        name: input.name,
        description: input.description || null,
        permissions: input.permissions,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["team", "roles"] }),
  });
}

export function useUpdateRole() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; name: string; description?: string; permissions: string[] }) =>
      api.put(`/api/v1/roles/${input.id}`, {
        name: input.name,
        description: input.description || null,
        permissions: input.permissions,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["team", "roles"] }),
  });
}

export function useDeleteRole() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/roles/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["team", "roles"] }),
  });
}
