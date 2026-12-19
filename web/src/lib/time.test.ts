import { describe, expect, it } from 'vitest';
import { isStale, lastSeen } from './time';

describe('lastSeen', () => {
  const now = new Date('2026-12-19T12:00:00Z');

  it('says when a phone has never reported', () => {
    expect(lastSeen('', now)).toBe('Not set up yet');
  });

  it('reads PocketBase dates', () => {
    expect(lastSeen('2026-12-19 11:59:30.000Z', now)).toBe('Seen just now');
    expect(lastSeen('2026-12-19 11:45:00.000Z', now)).toBe('Seen 15 min ago');
    expect(lastSeen('2026-12-19 09:00:00.000Z', now)).toBe('Seen 3 h ago');
    expect(lastSeen('2026-12-18 12:00:00.000Z', now)).toBe('Seen 1 day ago');
    expect(lastSeen('2026-12-15 12:00:00.000Z', now)).toBe('Seen 4 days ago');
  });
});

describe('isStale', () => {
  const now = new Date('2026-12-19T12:00:00Z');

  it('is fresh within three hours', () => {
    expect(isStale('2026-12-19 09:30:00.000Z', now)).toBe(false);
  });

  it('is stale after three hours, or without a time', () => {
    expect(isStale('2026-12-19 08:59:00.000Z', now)).toBe(true);
    expect(isStale('', now)).toBe(true);
  });
});
