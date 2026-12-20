import { describe, expect, it } from 'vitest';
import { askFromUrl, askStatus, isOpen, latest, type Ask } from './asks';

const now = new Date('2026-12-20T12:00:00Z');
const ask = (over: Partial<Ask>): Ask =>
  ({
    id: 'a',
    from: 'me',
    to: 'sam',
    status: 'open',
    expires: '2026-12-20 12:10:00.000Z',
    answered_at: '',
    created: '2026-12-20 11:55:00.000Z',
    ...over,
  }) as Ask;

describe('asks', () => {
  it('is open until it expires or is answered', () => {
    expect(isOpen(ask({}), now)).toBe(true);
    expect(isOpen(ask({ expires: '2026-12-20 11:59:00.000Z' }), now)).toBe(false);
    expect(isOpen(ask({ status: 'shared' }), now)).toBe(false);
  });

  it('finds the newest ask between two people', () => {
    const asks = [
      ask({ id: 'old', created: '2026-12-20 10:00:00.000Z' }),
      ask({ id: 'new' }),
      ask({ id: 'other', from: 'sam', to: 'me' }),
    ];
    expect(latest(asks, 'me', 'sam')?.id).toBe('new');
    expect(latest(asks, 'me', 'kim')).toBeUndefined();
  });

  it('says how the ask went', () => {
    expect(askStatus(ask({}), now)).toMatch(/waiting/);
    expect(askStatus(ask({ status: 'shared' }), now)).toMatch(/Shared/);
    expect(askStatus(ask({ expires: '2026-12-20 11:00:00.000Z' }), now)).toMatch(/answer/);
  });

  it('reads the ask from a notification link', () => {
    expect(askFromUrl('?ask=abc&action=share')).toEqual({ id: 'abc', action: 'share' });
    expect(askFromUrl('?ask=abc')).toEqual({ id: 'abc', action: '' });
    expect(askFromUrl('')).toBeNull();
  });
});
