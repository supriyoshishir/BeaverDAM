"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { Bell, Check, Languages, LogOut, Menu, PanelLeft, UserCog } from "lucide-react";

import { locales, localeNames, type Locale } from "@/i18n/config";
import { useSetLocale } from "@/lib/use-locale";
import { GlobalSearch } from "@/components/layout/global-search";
import { Avatar } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  useAuthStore,
  useAvailableTenants,
  useTenant,
  useUser,
} from "@/lib/auth";
import { formatRelativeTime, initials } from "@/lib/format";
import { notificationHref } from "@/lib/notification-link";
import {
  useMarkAllNotificationsRead,
  useMarkNotificationRead,
  useNotifications,
} from "@/hooks/use-notifications";

export function Topbar({
  onMenuClick,
  onToggleCollapse,
}: {
  onMenuClick: () => void;
  onToggleCollapse: () => void;
}) {
  return (
    <header className="flex h-14 shrink-0 items-center gap-2 border-b border-border bg-background px-3">
      <Button
        variant="ghost"
        size="icon"
        className="md:hidden"
        onClick={onMenuClick}
        aria-label="Open navigation"
      >
        <Menu className="size-4" />
      </Button>
      <Button
        variant="ghost"
        size="icon"
        className="hidden md:inline-flex"
        onClick={onToggleCollapse}
        aria-label="Toggle sidebar"
      >
        <PanelLeft className="size-4" />
      </Button>

      <GlobalSearch />

      <div className="ml-auto flex items-center gap-1">
        <NotificationsMenu />
        <UserMenu />
      </div>
    </header>
  );
}

function NotificationsMenu() {
  const router = useRouter();
  const { data } = useNotifications();
  const markAll = useMarkAllNotificationsRead();
  const markRead = useMarkNotificationRead();
  const unread = data?.unreadCount ?? 0;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <span className="relative inline-flex size-8 items-center justify-center rounded-lg text-muted-foreground hover:bg-muted hover:text-foreground">
          <Bell className="size-4" />
          {unread > 0 && (
            <span className="absolute -right-0.5 -top-0.5 flex size-4 items-center justify-center rounded-full bg-primary text-[10px] font-semibold text-primary-foreground">
              {unread > 9 ? "9+" : unread}
            </span>
          )}
        </span>
      </DropdownMenuTrigger>
      <DropdownMenuContent className="w-80">
        <div className="flex items-center justify-between px-2 py-1.5">
          <span className="text-sm font-semibold">Notifications</span>
          {unread > 0 && (
            <button
              onClick={() => markAll.mutate()}
              className="flex items-center gap-1 text-xs text-primary hover:underline"
            >
              <Check className="size-3" /> Mark all read
            </button>
          )}
        </div>
        <DropdownMenuSeparator />
        {!data || data.items.length === 0 ? (
          <p className="px-2 py-6 text-center text-sm text-muted-foreground">
            You&apos;re all caught up.
          </p>
        ) : (
          <div className="max-h-80 overflow-y-auto">
            {data.items.map((n) => {
              const href = notificationHref(n);
              return (
                <button
                  key={n.id}
                  onClick={() => {
                    if (!n.isRead) markRead.mutate(n.id);
                    if (href) router.push(href);
                  }}
                  className="flex w-full flex-col gap-0.5 rounded-md px-2 py-2 text-left hover:bg-muted"
                >
                  <div className="flex items-center gap-2">
                    {!n.isRead && (
                      <span className="size-1.5 shrink-0 rounded-full bg-primary" />
                    )}
                    <span className="truncate text-sm font-medium">{n.title}</span>
                  </div>
                  {n.body && (
                    <span className="line-clamp-2 text-xs text-muted-foreground">
                      {n.body}
                    </span>
                  )}
                  <span className="text-[11px] text-muted-foreground">
                    {formatRelativeTime(n.createdAt)}
                  </span>
                </button>
              );
            })}
          </div>
        )}
        <DropdownMenuSeparator />
        <Link
          href="/notifications"
          className="block rounded-md px-2 py-1.5 text-center text-xs text-primary hover:bg-muted"
        >
          View all notifications
        </Link>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

function UserMenu() {
  const router = useRouter();
  const user = useUser();
  const tenant = useTenant();
  const tenants = useAvailableTenants();
  const logout = useAuthStore((s) => s.logout);
  const switchTenant = useAuthStore((s) => s.switchTenant);
  const tc = useTranslations("common");
  const tl = useTranslations("language");
  const activeLocale = useLocale();
  const setLocale = useSetLocale();

  if (!user) return null;

  async function onLogout() {
    await logout();
    router.replace("/login");
  }

  const others = tenants.filter((t) => t.id !== tenant?.id);

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <Avatar
          src={user.avatarUrl}
          alt={user.displayName}
          fallback={initials(user.displayName)}
        />
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        <div className="px-2 py-1.5">
          <p className="truncate text-sm font-medium">{user.displayName}</p>
          <p className="truncate text-xs text-muted-foreground">{user.email}</p>
          {tenant?.name && (
            <Badge variant="secondary" className="mt-1.5">
              {tenant.name}
            </Badge>
          )}
        </div>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={() => router.push("/settings")}>
          <UserCog className="size-4" />
          {tc("profileSettings")}
        </DropdownMenuItem>

        {others.length > 0 && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuLabel>{tc("switchWorkspace")}</DropdownMenuLabel>
            {others.map((t) => (
              <DropdownMenuItem key={t.id} onSelect={() => switchTenant(t.id)}>
                {t.name}
              </DropdownMenuItem>
            ))}
          </>
        )}

        <DropdownMenuSeparator />
        <DropdownMenuLabel>
          <span className="flex items-center gap-1.5">
            <Languages className="size-3.5" /> {tl("label")}
          </span>
        </DropdownMenuLabel>
        {locales.map((l) => (
          <DropdownMenuItem key={l} onSelect={() => setLocale(l)}>
            <Check className={`size-4 ${l === activeLocale ? "opacity-100" : "opacity-0"}`} />
            {localeNames[l as Locale]}
          </DropdownMenuItem>
        ))}

        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={onLogout} className="text-destructive">
          <LogOut className="size-4" />
          {tc("signOut")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
