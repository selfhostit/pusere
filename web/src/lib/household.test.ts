import { describe, expect, it } from 'vitest';
import type { User } from './pb';
import { displayName, initials, isPaused, personColor } from './household.svelte';

const people = [
  { id: 'a', email: 'alex@example.com', name: '' },
  { id: 'b', email: 'sam@example.com', name: 'Sam Lee' },
] as User[];

describe('people', () => {
  it('gives each person their own colour, in the order they joined', () => {
    expect(personColor(people, 'a')).not.toBe(personColor(people, 'b'));
    expect(personColor(people, 'a')).toBe(personColor(people, 'a'));
  });

  it('names people by name, or by their email', () => {
    expect(displayName(people[0])).toBe('alex');
    expect(displayName(people[1])).toBe('Sam Lee');
    expect(displayName(undefined)).toBe('Someone');
  });

  it('makes two-letter markers', () => {
    expect(initials('Sam Lee')).toBe('SL');
    expect(initials('alex')).toBe('AL');
    expect(initials('')).toBe('?');
  });
});

describe('isPaused', () => {
  const now = new Date('2026-12-20T12:00:00Z');
  it('is paused until the time it ends', () => {
    expect(isPaused({ paused_until: '2026-12-20 13:00:00.000Z' } as User, now)).toBe(true);
    expect(isPaused({ paused_until: '2026-12-20 11:00:00.000Z' } as User, now)).toBe(false);
    expect(isPaused({ paused_until: '' } as User, now)).toBe(false);
    expect(isPaused(undefined, now)).toBe(false);
  });
});
