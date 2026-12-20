import type { RecordModel } from 'pocketbase';
import { distance } from '../../lib/map/places';

/** One day of someone's history, from GET /api/app/track. */
export interface Track {
  day: string;
  from: string;
  to: string;
  track: [number, number, number][]; // lon, lat, unix seconds
  stays: { lat: number; lon: number; from: string; to: string }[];
  distance: number; // meters
}

export interface DayShare extends RecordModel {
  owner: string;
  viewer: string;
  day: string;
  status: 'open' | 'shared' | 'declined' | 'expired' | 'revoked';
  expires: string;
}

export interface Place extends RecordModel {
  name: string;
  lat: number;
  lon: number;
  radius: number;
}

/** The named place a point is in, if any (the nearest whose radius covers it). */
export function placeAt(places: Place[], lat: number, lon: number): Place | undefined {
  let best: Place | undefined;
  let bestDistance = Infinity;
  for (const p of places) {
    const d = distance(lon, lat, p.lon, p.lat);
    if (d <= (p.radius || 100) && d < bestDistance) {
      best = p;
      bestDistance = d;
    }
  }
  return best;
}

/** Where on the route someone was at a time: the last point at or before it. */
export function pointAt(track: Track['track'], unix: number): Track['track'][number] | undefined {
  let found = track[0];
  for (const p of track) {
    if (p[2] > unix) break;
    found = p;
  }
  return found;
}

/** "3.4 km" or "800 m". */
export function formatDistance(meters: number): string {
  return meters >= 1000 ? `${(meters / 1000).toFixed(1)} km` : `${Math.round(meters)} m`;
}

/** The newest ask for a day between a viewer and an owner. */
export function shareFor(shares: DayShare[], owner: string, viewer: string, day: string) {
  return shares
    .filter((s) => s.owner === owner && s.viewer === viewer && s.day === day)
    .sort((a, b) => b.created.localeCompare(a.created))[0];
}

/** The person and day in an address like #/history?user=abc&day=2026-12-12. */
export function historyFromHash(hash: string): { user: string; day: string } {
  const q = new URLSearchParams(hash.split('?')[1] ?? '');
  return { user: q.get('user') ?? '', day: q.get('day') ?? '' };
}
