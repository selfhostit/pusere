import { describe, expect, it } from 'vitest';
import { addDays, dayOf, dayRange, formatDay } from './days';

describe('days', () => {
  it('counts days across months and years', () => {
    expect(addDays('2026-12-31', 1)).toBe('2027-01-01');
    expect(addDays('2026-03-01', -1)).toBe('2026-02-28');
    expect(dayOf(new Date(2026, 11, 20, 23, 59))).toBe('2026-12-20');
  });

  it('turns days into a range of whole days', () => {
    const r = dayRange('2026-12-12', '2026-12-13');
    expect(r.from).toEqual(new Date(2026, 11, 12));
    expect(r.to).toEqual(new Date(2026, 11, 14));
  });

  it('shows the year only when it is not this year', () => {
    const now = new Date(2026, 11, 20);
    expect(formatDay('2026-12-12', now)).not.toMatch(/2026/);
    expect(formatDay('2025-12-12', now)).toMatch(/2025/);
  });
});
