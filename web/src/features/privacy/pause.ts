// When a pause ends, as a PocketBase date. "Until I turn it back on" is far in the future.

export type PauseFor = 'hour' | 'tomorrow' | 'off';

export const FOREVER = '2999-12-31 00:00:00.000Z';

export function pauseUntil(choice: PauseFor, now: Date = new Date()): string {
  if (choice === 'off') return FOREVER;
  const end = new Date(now);
  if (choice === 'hour') end.setHours(end.getHours() + 1);
  else {
    // tomorrow at 7 in the morning, this device's time
    end.setDate(end.getDate() + 1);
    end.setHours(7, 0, 0, 0);
  }
  return end.toISOString().replace('T', ' ');
}

/** How a pause reads: "until 15:30", "until Mon 07:00" or "until you turn sharing back on". */
export function pausedText(until: string, now: Date = new Date()): string {
  if (until >= '2999') return 'until you turn sharing back on';
  const end = new Date(until.replace(' ', 'T'));
  const time = end.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  const sameDay = end.toDateString() === now.toDateString();
  return sameDay
    ? `until ${time}`
    : `until ${end.toLocaleDateString([], { weekday: 'short' })} ${time}`;
}

/** The start and end of whole local days, from and to inclusive (dates as YYYY-MM-DD). */
export function dayRange(from: string, to: string): { from: Date; to: Date } {
  const start = new Date(`${from}T00:00:00`);
  const end = new Date(`${to}T00:00:00`);
  end.setDate(end.getDate() + 1);
  return { from: start, to: end };
}
