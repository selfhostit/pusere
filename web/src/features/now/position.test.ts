import { describe, expect, it } from 'vitest';
import { isStale } from '../../lib/time';
import { isOlderFix, lastContact } from './position';

describe('lastContact', () => {
  const now = new Date('2026-12-19T12:00:00Z');

  it('counts a phone that lies still as reporting', () => {
    const p = { at: '2026-12-19 02:00:00.000Z', reported: '2026-12-19 11:50:00.000Z' };
    expect(isStale(lastContact(p), now)).toBe(false);
    expect(isOlderFix(p)).toBe(true);
  });

  it('marks a phone that made no contact for hours', () => {
    const p = { at: '2026-12-19 02:00:00.000Z', reported: '2026-12-19 02:00:05.000Z' };
    expect(isStale(lastContact(p), now)).toBe(true);
    expect(isOlderFix(p)).toBe(false);
  });

  it('counts a location shared from the web app, or stored before contact was kept', () => {
    const shared = { at: '2026-12-19 11:55:00.000Z', reported: '2026-12-19 02:00:00.000Z' };
    expect(lastContact(shared)).toBe(shared.at);
    expect(isOlderFix(shared)).toBe(false);
    expect(lastContact({ at: shared.at, reported: '' })).toBe(shared.at);
  });
});
