import { describe, expect, it } from 'vitest';
import { dayRange, FOREVER, pausedText, pauseUntil } from './pause';

describe('pause', () => {
  const now = new Date(2026, 11, 20, 14, 30);

  it('ends in an hour, tomorrow morning or never', () => {
    expect(new Date(pauseUntil('hour', now).replace(' ', 'T'))).toEqual(
      new Date(2026, 11, 20, 15, 30),
    );
    expect(new Date(pauseUntil('tomorrow', now).replace(' ', 'T'))).toEqual(
      new Date(2026, 11, 21, 7, 0),
    );
    expect(pauseUntil('off', now)).toBe(FOREVER);
  });

  it('says until when', () => {
    expect(pausedText(FOREVER, now)).toMatch(/turn sharing back on/);
    expect(pausedText(pauseUntil('hour', now), now)).toMatch(/^until \d/);
  });

  it('turns days into a range of whole days', () => {
    const r = dayRange('2026-12-12', '2026-12-13');
    expect(r.from).toEqual(new Date(2026, 11, 12));
    expect(r.to).toEqual(new Date(2026, 11, 14));
  });
});
