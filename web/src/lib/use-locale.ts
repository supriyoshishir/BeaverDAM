"use client";

import { useRouter } from "next/navigation";

import { LOCALE_COOKIE, type Locale } from "@/i18n/config";

/**
 * Returns a setter that persists the chosen locale in a cookie and re-renders
 * server components (which read the cookie) so messages update without a full
 * page reload. The internal app carries locale in this cookie, not the URL.
 */
export function useSetLocale() {
  const router = useRouter();
  return (locale: Locale) => {
    document.cookie = `${LOCALE_COOKIE}=${locale}; path=/; max-age=31536000; samesite=lax`;
    router.refresh();
  };
}
