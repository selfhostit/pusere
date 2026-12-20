import { describe, expect, it } from 'vitest';
import {
  formatDistance,
  historyFromHash,
  placeAt,
  pointAt,
  shareFor,
  type DayShare,
  type Place,
} from './history';

describe('history', () => {
  it('finds the named place a point is in', () => {
    const places = [
      { name: 'Home', lat: 50, lon: 4, radius: 100 },
      { name: 'Work', lat: 50.01, lon: 4, radius: 100 },
    ] as Place[];
    expect(placeAt(places, 50.0005, 4)?.name).toBe('Home');
    expect(placeAt(places, 50.005, 4)).toBeUndefined();
  });

  it('finds where someone was at a time', () => {
    const track: [number, number, number][] = [
      [4, 50, 100],
      [4.1, 50.1, 200],
      [4.2, 50.2, 300],
    ];
    expect(pointAt(track, 250)?.[2]).toBe(200);
    expect(pointAt(track, 50)?.[2]).toBe(100);
    expect(pointAt([], 50)).toBeUndefined();
  });

  it('formats distances', () => {
    expect(formatDistance(3420)).toBe('3.4 km');
    expect(formatDistance(800.4)).toBe('800 m');
  });

  it('finds the newest ask for a day', () => {
    const shares = [
      { owner: 'a', viewer: 'b', day: '2026-12-12', status: 'declined', created: '1' },
      { owner: 'a', viewer: 'b', day: '2026-12-12', status: 'open', created: '2' },
    ] as unknown as DayShare[];
    expect(shareFor(shares, 'a', 'b', '2026-12-12')?.status).toBe('open');
    expect(shareFor(shares, 'a', 'b', '2026-12-13')).toBeUndefined();
  });

  it('reads the person and day from the address', () => {
    expect(historyFromHash('#/history?user=abc&day=2026-12-12')).toEqual({
      user: 'abc',
      day: '2026-12-12',
    });
    expect(historyFromHash('#/history')).toEqual({ user: '', day: '' });
  });
});
