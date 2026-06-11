"use client";

import * as React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import {
  BarChart3,
  FolderOpen,
  GitPullRequest,
  Image as ImageIcon,
  LayoutDashboard,
  Settings,
  Users,
  type LucideIcon,
} from "lucide-react";

import { cn } from "@/lib/utils";
import { useAuthStore } from "@/lib/auth";

interface NavItem {
  href: string;
  tkey: string; // key under the `nav` message namespace
  icon: LucideIcon;
  perm?: string;
}

const NAV_ITEMS: NavItem[] = [
  { href: "/dashboard", tkey: "dashboard", icon: LayoutDashboard },
  { href: "/assets", tkey: "assets", icon: ImageIcon },
  { href: "/collections", tkey: "collections", icon: FolderOpen },
  { href: "/workflows", tkey: "workflows", icon: GitPullRequest },
  { href: "/analytics", tkey: "analytics", icon: BarChart3 },
  { href: "/settings", tkey: "settings", icon: Settings, perm: "tenant:settings" },
  { href: "/users", tkey: "users", icon: Users, perm: "user:manage" },
];

export function Sidebar({
  collapsed,
  onNavigate,
}: {
  collapsed: boolean;
  onNavigate?: () => void;
}) {
  const pathname = usePathname();
  const permissions = useAuthStore((s) => s.permissions);
  const t = useTranslations("nav");

  const visible = NAV_ITEMS.filter(
    (item) => !item.perm || permissions.includes(item.perm),
  );

  return (
    <nav aria-label="Primary" className="flex flex-1 flex-col gap-0.5 p-2">
      {visible.map((item) => {
        const active =
          pathname === item.href || pathname.startsWith(item.href + "/");
        const Icon = item.icon;
        const label = t(item.tkey);
        return (
          <Link
            key={item.href}
            href={item.href}
            onClick={onNavigate}
            title={collapsed ? label : undefined}
            aria-current={active ? "page" : undefined}
            className={cn(
              "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
              collapsed && "justify-center px-0",
              active
                ? "bg-primary/10 text-primary"
                : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
          >
            <Icon className="size-4 shrink-0" aria-hidden="true" />
            {!collapsed && <span className="truncate">{label}</span>}
          </Link>
        );
      })}
    </nav>
  );
}
