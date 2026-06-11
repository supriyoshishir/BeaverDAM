"use client";

import { useLocale } from "next-intl";
import { Check, Languages } from "lucide-react";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { locales, localeNames, type Locale } from "@/i18n/config";
import { useSetLocale } from "@/lib/use-locale";

/** Visible language toggle (used in the public portal header). */
export function LanguageSwitcher() {
  const active = useLocale();
  const setLocale = useSetLocale();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger>
        <span
          className="inline-flex h-9 items-center gap-1.5 rounded-lg border border-border px-2.5 text-sm hover:bg-muted"
          aria-label="Language"
        >
          <Languages className="size-4" />
          {localeNames[active as Locale] ?? active}
        </span>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        {locales.map((l) => (
          <DropdownMenuItem key={l} onSelect={() => setLocale(l)}>
            <Check
              className={`size-4 ${l === active ? "opacity-100" : "opacity-0"}`}
            />
            {localeNames[l]}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
