import { describe, expect, it } from 'vitest';
import { lastSeen } from './lastSeen';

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
