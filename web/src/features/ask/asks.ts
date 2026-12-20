import type { RecordModel } from 'pocketbase';

export interface Ask extends RecordModel {
  from: string;
  to: string;
  status: 'open' | 'shared' | 'declined' | 'expired';
  expires: string;
  answered_at: string;
}

/** Whether an ask can still be answered. */
export function isOpen(ask: Ask, now: Date = new Date()): boolean {
  return ask.status === 'open' && new Date(ask.expires.replace(' ', 'T')) > now;
}

/** The newest ask from one person to another, if any. */
export function latest(asks: Ask[], from: string, to: string): Ask | undefined {
  return asks
    .filter((a) => a.from === from && a.to === to)
    .sort((a, b) => b.created.localeCompare(a.created))[0];
}

/** What the asker sees about their ask. */
export function askStatus(ask: Ask, now: Date = new Date()): string {
  if (isOpen(ask, now)) return 'Asked, waiting for an answer';
  if (ask.status === 'shared') return 'Shared their location';
  if (ask.status === 'declined') return "Can't share right now";
  return "Didn't answer";
}

/** The ask and answer a notification button opened the app with (?ask=id&action=share). */
export function askFromUrl(search: string): { id: string; action: string } | null {
  const q = new URLSearchParams(search);
  const id = q.get('ask');
  return id ? { id, action: q.get('action') ?? '' } : null;
}
