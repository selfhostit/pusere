// Calendar days as YYYY-MM-DD, in this device's time zone.

/** The day a date falls on here. */
export function dayOf(date: Date): string {
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, '0');
  const d = String(date.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

export function today(): string {
  return dayOf(new Date());
}

export function addDays(day: string, n: number): string {
  const d = new Date(`${day}T12:00:00`);
  d.setDate(d.getDate() + n);
  return dayOf(d);
}

/** "Sat 12 December", with the year when it isn't this year. */
export function formatDay(day: string, now: Date = new Date()): string {
  const d = new Date(`${day}T12:00:00`);
  return d.toLocaleDateString([], {
    weekday: 'short',
    day: 'numeric',
    month: 'long',
    year: d.getFullYear() === now.getFullYear() ? undefined : 'numeric',
  });
}

/** The start and end of whole days here, from and to inclusive. */
export function dayRange(from: string, to: string): { from: Date; to: Date } {
  return { from: new Date(`${from}T00:00:00`), to: new Date(`${addDays(to, 1)}T00:00:00`) };
}

/** This device's time zone, e.g. Europe/Brussels. */
export function timeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone;
}
