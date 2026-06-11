"use client";

import * as React from "react";
import { Check, Loader2, Minus, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { Avatar } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogBody,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ConfirmDialog } from "@/components/assets/confirm-dialog";
import { RequirePermission } from "@/components/auth/require-permission";
import { useUser } from "@/lib/auth";
import { initials } from "@/lib/format";
import { PERMISSION_CATALOG } from "@/lib/rbac-catalog";
import {
  type Member,
  type Role,
  useChangeMemberRole,
  useCreateRole,
  useDeleteRole,
  useInviteMember,
  useMembers,
  useRemoveMember,
  useRoles,
  useUpdateRole,
} from "@/hooks/use-team";

export default function UsersPage() {
  return (
    <RequirePermission perm="user:manage">
      <UsersInner />
    </RequirePermission>
  );
}

function UsersInner() {
  const [tab, setTab] = React.useState("members");
  return (
    <div className="mx-auto max-w-4xl p-6">
      <h1 className="mb-4 font-heading text-2xl font-semibold tracking-tight">
        User management
      </h1>
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value="members">Members</TabsTrigger>
          <TabsTrigger value="roles">Roles</TabsTrigger>
        </TabsList>
        <TabsContent value="members" className="pt-4">
          <MembersTab />
        </TabsContent>
        <TabsContent value="roles" className="pt-4">
          <RolesTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}

// ── Members ─────────────────────────────────────────────────────────────────

function MembersTab() {
  const me = useUser();
  const members = useMembers();
  const roles = useRoles();
  const changeRole = useChangeMemberRole();
  const remove = useRemoveMember();
  const [inviteOpen, setInviteOpen] = React.useState(false);
  const [removing, setRemoving] = React.useState<Member | null>(null);

  return (
    <div>
      <div className="mb-3 flex justify-end">
        <Button onClick={() => setInviteOpen(true)}>
          <Plus className="size-4" />
          Invite user
        </Button>
      </div>

      {members.isLoading ? (
        <Centered />
      ) : (
        <div className="overflow-hidden rounded-xl border border-border">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-xs text-muted-foreground">
                <th className="p-3 font-medium">Member</th>
                <th className="p-3 font-medium">Role</th>
                <th className="p-3 font-medium">Status</th>
                <th className="p-3" />
              </tr>
            </thead>
            <tbody>
              {(members.data ?? []).map((m) => {
                const isMe = me?.id === m.userId;
                return (
                  <tr key={m.userId} className="border-b border-border last:border-0">
                    <td className="p-3">
                      <div className="flex items-center gap-2">
                        <Avatar fallback={initials(m.displayName || m.email)} className="size-7" />
                        <span className="font-medium">{m.email}</span>
                        {isMe && <Badge variant="secondary">You</Badge>}
                      </div>
                    </td>
                    <td className="p-3">
                      <select
                        className="rounded-md border border-border bg-transparent px-2 py-1 text-sm disabled:opacity-50"
                        value={m.roleId}
                        disabled={isMe || changeRole.isPending}
                        onChange={(e) =>
                          changeRole.mutate(
                            { userId: m.userId, roleId: e.target.value },
                            { onError: (err) => toast.error(String(err)) },
                          )
                        }
                      >
                        {(roles.data ?? []).map((r) => (
                          <option key={r.id} value={r.id}>
                            {r.name}
                          </option>
                        ))}
                      </select>
                    </td>
                    <td className="p-3">
                      <Badge variant={m.isActive ? "success" : "secondary"}>
                        {m.isActive ? "Active" : "Inactive"}
                      </Badge>
                    </td>
                    <td className="p-3 text-right">
                      {!isMe && m.isActive && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setRemoving(m)}
                          aria-label={`Remove ${m.email}`}
                        >
                          <Trash2 className="size-4 text-destructive" />
                        </Button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <InviteDialog
        open={inviteOpen}
        onOpenChange={setInviteOpen}
        roles={roles.data ?? []}
      />
      <ConfirmDialog
        open={removing !== null}
        onOpenChange={(o) => !o && setRemoving(null)}
        title="Remove member?"
        description={`${removing?.email} will lose access to this workspace.`}
        confirmLabel="Remove"
        destructive
        onConfirm={() => {
          if (removing) {
            remove.mutate(removing.userId, {
              onError: (err) => toast.error(String(err)),
            });
          }
          setRemoving(null);
        }}
      />
    </div>
  );
}

function InviteDialog({
  open,
  onOpenChange,
  roles,
}: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  roles: Role[];
}) {
  const invite = useInviteMember();
  const [email, setEmail] = React.useState("");
  const [displayName, setDisplayName] = React.useState("");
  const [roleName, setRoleName] = React.useState("");

  // Default to viewer (or the first role) without an effect.
  const defaultRole =
    roles.find((r) => r.name === "viewer")?.name ?? roles[0]?.name ?? "";
  const effectiveRole = roleName || defaultRole;

  function submit(e: React.FormEvent) {
    e.preventDefault();
    invite.mutate(
      { email, displayName, roleName: effectiveRole },
      {
        onSuccess: () => {
          toast.success("Invitation sent");
          setEmail("");
          setDisplayName("");
          onOpenChange(false);
        },
        onError: (err) => toast.error(String(err)),
      },
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogHeader>
        <DialogTitle>Invite a member</DialogTitle>
      </DialogHeader>
      <form onSubmit={submit}>
        <DialogBody className="flex flex-col gap-3">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="invite-email">Email</Label>
            <Input
              id="invite-email"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="teammate@company.com"
            />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="invite-name">Display name (optional)</Label>
            <Input
              id="invite-name"
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="invite-role">Role</Label>
            <select
              id="invite-role"
              className="rounded-md border border-border bg-transparent px-2 py-2 text-sm"
              value={effectiveRole}
              onChange={(e) => setRoleName(e.target.value)}
            >
              {roles.map((r) => (
                <option key={r.id} value={r.name}>
                  {r.name}
                </option>
              ))}
            </select>
          </div>
        </DialogBody>
        <DialogFooter>
          <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
            Cancel
          </Button>
          <Button type="submit" disabled={invite.isPending}>
            {invite.isPending && <Loader2 className="size-4 animate-spin" />}
            Send invite
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}

// ── Roles ───────────────────────────────────────────────────────────────────

function RolesTab() {
  const roles = useRoles();
  const del = useDeleteRole();
  const [editing, setEditing] = React.useState<Role | null>(null);
  const [creating, setCreating] = React.useState(false);
  const [deleting, setDeleting] = React.useState<Role | null>(null);

  return (
    <div>
      <div className="mb-3 flex justify-end">
        <Button onClick={() => setCreating(true)}>
          <Plus className="size-4" />
          New role
        </Button>
      </div>

      {roles.isLoading ? (
        <Centered />
      ) : (
        <div className="flex flex-col gap-4">
          {(roles.data ?? []).map((role) => (
            <RoleCard
              key={role.id}
              role={role}
              onEdit={() => setEditing(role)}
              onDelete={() => setDeleting(role)}
            />
          ))}
        </div>
      )}

      {(creating || editing) && (
        <RoleDialog
          role={editing}
          onClose={() => {
            setCreating(false);
            setEditing(null);
          }}
        />
      )}
      <ConfirmDialog
        open={deleting !== null}
        onOpenChange={(o) => !o && setDeleting(null)}
        title="Delete role?"
        description={`The "${deleting?.name}" role will be removed.`}
        confirmLabel="Delete"
        destructive
        onConfirm={() => {
          if (deleting) {
            del.mutate(deleting.id, { onError: (err) => toast.error(String(err)) });
          }
          setDeleting(null);
        }}
      />
    </div>
  );
}

function RoleCard({
  role,
  onEdit,
  onDelete,
}: {
  role: Role;
  onEdit: () => void;
  onDelete: () => void;
}) {
  const granted = new Set(role.permissions);
  return (
    <div className="rounded-xl border border-border">
      <div className="flex items-center justify-between border-b border-border p-3">
        <div>
          <span className="font-medium capitalize">{role.name.replace("_", " ")}</span>
          <p className="text-xs text-muted-foreground">
            {role.description ?? `${role.memberCount} member${role.memberCount === 1 ? "" : "s"}`}
          </p>
        </div>
        <div className="flex items-center gap-2">
          {role.isSystem ? (
            <Badge variant="secondary">System</Badge>
          ) : (
            <>
              <Button variant="ghost" size="sm" onClick={onEdit}>
                Edit
              </Button>
              <Button variant="ghost" size="sm" onClick={onDelete} aria-label={`Delete ${role.name}`}>
                <Trash2 className="size-4 text-destructive" />
              </Button>
            </>
          )}
        </div>
      </div>
      <div className="grid grid-cols-1 gap-3 p-3 sm:grid-cols-3">
        {PERMISSION_CATALOG.map((cat) => (
          <div key={cat.key}>
            <p className="mb-1 text-xs font-semibold uppercase text-muted-foreground">
              {cat.label}
            </p>
            <ul className="flex flex-col gap-0.5">
              {cat.permissions.map((p) => {
                const has = granted.has(p.code);
                return (
                  <li
                    key={p.code}
                    className={`flex items-center gap-1.5 text-xs ${
                      has ? "text-foreground" : "text-muted-foreground/50"
                    }`}
                  >
                    {has ? (
                      <Check className="size-3 text-green-600" />
                    ) : (
                      <Minus className="size-3" />
                    )}
                    {p.label}
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </div>
    </div>
  );
}

function RoleDialog({ role, onClose }: { role: Role | null; onClose: () => void }) {
  const create = useCreateRole();
  const update = useUpdateRole();
  const [name, setName] = React.useState(role?.name ?? "");
  const [selected, setSelected] = React.useState<Set<string>>(
    new Set(role?.permissions ?? []),
  );
  const pending = create.isPending || update.isPending;

  function toggle(code: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(code)) next.delete(code);
      else next.add(code);
      return next;
    });
  }

  function submit(e: React.FormEvent) {
    e.preventDefault();
    const permissions = [...selected];
    const opts = {
      onSuccess: () => {
        toast.success(role ? "Role updated" : "Role created");
        onClose();
      },
      onError: (err: unknown) => toast.error(String(err)),
    };
    if (role) update.mutate({ id: role.id, name, permissions }, opts);
    else create.mutate({ name, permissions }, opts);
  }

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()} widthClassName="max-w-2xl">
      <DialogHeader>
        <DialogTitle>{role ? `Edit ${role.name}` : "New role"}</DialogTitle>
      </DialogHeader>
      <form onSubmit={submit}>
        <DialogBody className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="role-name">Name</Label>
            <Input
              id="role-name"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Brand Reviewer"
            />
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            {PERMISSION_CATALOG.map((cat) => (
              <div key={cat.key}>
                <p className="mb-1 text-xs font-semibold uppercase text-muted-foreground">
                  {cat.label}
                </p>
                <ul className="flex flex-col gap-1">
                  {cat.permissions.map((p) => (
                    <li key={p.code}>
                      <label className="flex items-center gap-2 text-xs">
                        <input
                          type="checkbox"
                          checked={selected.has(p.code)}
                          onChange={() => toggle(p.code)}
                        />
                        {p.label}
                      </label>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </DialogBody>
        <DialogFooter>
          <Button type="button" variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={pending}>
            {pending && <Loader2 className="size-4 animate-spin" />}
            {role ? "Save" : "Create role"}
          </Button>
        </DialogFooter>
      </form>
    </Dialog>
  );
}

function Centered() {
  return (
    <div className="flex justify-center py-12">
      <Loader2 className="size-5 animate-spin text-muted-foreground" />
    </div>
  );
}
