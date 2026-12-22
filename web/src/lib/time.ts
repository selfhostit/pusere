/** "Last seen" for a phone: when OwnTracks last reported, in words. */
export function lastSeen(at: string, now: Date = new Date()): string {
  if (!at) return 'Not set up yet';
  const seconds = (now.getTime() - new Date(at.replace(' ', 'T')).getTime()) / 1000;
  if (seconds < 90) return 'Seen just now';
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `Seen ${minutes} min ago`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `Seen ${hours} h ago`;
  const days = Math.round(hours / 24);
  return `Seen ${days} day${days === 1 ? '' : 's'} ago`;
}

/** A PocketBase date ("2026-12-19 11:59:30.000Z") as a Date. */
export function parseDate(at: string): Date {
  return new Date(at.replace(' ', 'T'));
}

/** True when a location is older than `hours`: the phone may have stopped reporting. */
export function isStale(at: string, now: Date = new Date(), hours = 3): boolean {
  return !at || now.getTime() - parseDate(at).getTime() > hours * 3600 * 1000;
}

/** The later of two PocketBase dates; either may be empty. */
export function later(a: string, b: string): string {
  if (!a || !b) return a || b;
  return parseDate(a) > parseDate(b) ? a : b;
}

/** The time of day in this device's locale, e.g. "14:20". */
export function clock(at: string): string {
  return parseDate(at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}
