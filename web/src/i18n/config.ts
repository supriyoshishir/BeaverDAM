export const locales = ["en", "fr"] as const;
export type Locale = (typeof locales)[number];

export const defaultLocale: Locale = "en";

export const localeNames: Record<Locale, string> = {
  en: "English",
  fr: "Français",
};

/** Cookie that carries the user's chosen locale (no URL prefix for the app). */
export const LOCALE_COOKIE = "beaverdam-locale";

export function isLocale(value: string | undefined): value is Locale {
  return value === "en" || value === "fr";
}
