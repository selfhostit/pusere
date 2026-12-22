import type { RecordModel } from 'pocketbase';
import { later, parseDate } from '../../lib/time';

/** Someone's newest location (the positions collection). */
export interface Position extends RecordModel {
  user: string;
  /** When this location was taken. */
  at: string;
  /** When their phone last made contact, empty if it hasn't since this was added. */
  reported: string;
  lat: number;
  lon: number;
  accuracy: number;
  battery: number;
  charging: boolean;
}

/**
 * When we last heard from someone. A phone that lies still repeats its last location
 * with that location's time, so contact counts, not only a new location.
 */
export function lastContact(p: Pick<Position, 'at' | 'reported'>): string {
  return later(p.at, p.reported);
}

/** Whether the location is clearly older than the last contact (15 minutes or more). */
export function isOlderFix(p: Pick<Position, 'at' | 'reported'>): boolean {
  const gap = parseDate(lastContact(p)).getTime() - parseDate(p.at).getTime();
  return gap >= 15 * 60 * 1000;
}
