// One place for time zones. Everything goes through Intl, so a zone name is
// never rendered by hand and a bad zone can never reach the formatter.
export const DEFAULT_ZONE = "Africa/Cairo";

/** True when Intl accepts the zone. Used before saving a user preference. */
export function isValidTimeZone(zone: string | null | undefined): boolean {
  if (!zone) return false;
  try {
    new Intl.DateTimeFormat("en", { timeZone: zone });
    return true;
  } catch {
    return false;
  }
}

/** Falls back to Cairo: a broken stored zone must not break a screen. */
export function safeZone(zone: string | null | undefined): string {
  return isValidTimeZone(zone) ? (zone as string) : DEFAULT_ZONE;
}

/** Local wall-clock date and time in the given zone, in the reader's locale. */
export function formatDateTime(
  value: string | Date,
  locale: string,
  zone: string | null | undefined,
): string {
  const date = typeof value === "string" ? new Date(value) : value;
  if (Number.isNaN(date.getTime())) return "";
  return new Intl.DateTimeFormat(locale === "ar" ? "ar-EG-u-ca-gregory-nu-latn" : "en-GB", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: safeZone(zone),
  }).format(date);
}

/** The zone's current UTC offset label, e.g. "GMT+2". */
export function zoneOffsetLabel(zone: string | null | undefined, at: Date = new Date()): string {
  const parts = new Intl.DateTimeFormat("en", {
    timeZone: safeZone(zone),
    timeZoneName: "shortOffset",
  }).formatToParts(at);
  return parts.find((p) => p.type === "timeZoneName")?.value ?? "";
}

/** Day, month name, year and time. `dateStyle: "medium"` renders numeric dates in ar-EG. */
export function formatDayTime(
  value: string | Date,
  locale: string,
  zone: string | null | undefined,
): string {
  const date = typeof value === "string" ? new Date(value) : value;
  if (Number.isNaN(date.getTime())) return "";
  return new Intl.DateTimeFormat(locale === "ar" ? "ar-EG-u-ca-gregory-nu-latn" : "en-GB", {
    day: "numeric",
    month: "long",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
    timeZone: safeZone(zone),
  }).format(date);
}

const intlLocale = (locale: string) => (locale === "ar" ? "ar-EG-u-ca-gregory-nu-latn" : "en-GB");

/** "Sunday 4 January", for grouping times by the reader's local day. */
export function formatDay(value: Date, locale: string, zone: string | null | undefined): string {
  return new Intl.DateTimeFormat(intlLocale(locale), {
    weekday: "long",
    day: "numeric",
    month: "long",
    timeZone: safeZone(zone),
  }).format(value);
}

/** The clock time only. */
export function formatTime(value: Date, locale: string, zone: string | null | undefined): string {
  return new Intl.DateTimeFormat(intlLocale(locale), {
    hour: "numeric",
    minute: "2-digit",
    timeZone: safeZone(zone),
  }).format(value);
}
