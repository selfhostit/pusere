import { describe, expect, it } from 'vitest';
import {
  canCancel,
  canUndo,
  importStatus,
  percent,
  previewText,
  undoQuestion,
  type ImportRecord,
} from './imports';

const rec = (over: Partial<ImportRecord>): ImportRecord =>
  ({
    id: 'i',
    status: 'preview',
    points: 412000,
    visits: 3180,
    first: '2019-03-02 10:00:00.000Z',
    last: '2026-12-10 10:00:00.000Z',
    progress: 0,
    added_points: 0,
    added_visits: 0,
    error: '',
    ...over,
  }) as ImportRecord;

describe('imports', () => {
  it('describes the preview', () => {
    const text = previewText(rec({}));
    expect(text).toContain(Number(412000).toLocaleString());
    expect(text).toContain(Number(3180).toLocaleString());
    expect(text).toMatch(/ to .*points.*visits/);
  });

  it('says where each import stands', () => {
    expect(importStatus(rec({ status: 'reading' }))).toBe('Reading the file…');
    expect(importStatus(rec({ status: 'running', progress: 42 }))).toMatch(/42%/);
    expect(importStatus(rec({ status: 'done', added_points: 5, added_visits: 2 }))).toBe(
      'Added 5 points and 2 visits',
    );
    expect(importStatus(rec({ status: 'failed', error: 'No locations.' }))).toBe('No locations.');
    expect(importStatus(rec({ status: 'undone' }))).toBe('Undone');
  });

  it('keeps progress between 0 and 100', () => {
    expect(percent(rec({ progress: 130 }))).toBe(100);
    expect(percent(rec({ progress: -1 }))).toBe(0);
  });

  it('asks before an undo', () => {
    expect(undoQuestion(rec({ added_points: 5, added_visits: 2 }))).toBe(
      'Delete the 5 points and 2 visits this import added?',
    );
  });

  it('allows cancel and undo where the server does', () => {
    expect(canCancel(rec({}))).toBe(true);
    expect(canUndo(rec({ status: 'done' }))).toBe(true);
    expect(canCancel(rec({ status: 'done' }))).toBe(false);
    // failed while reading: nothing was saved
    expect(canCancel(rec({ status: 'failed', points: 0, visits: 0 }))).toBe(true);
    // failed while importing: it may have saved some, so only undo
    expect(canUndo(rec({ status: 'failed', points: 10 }))).toBe(true);
    expect(canCancel(rec({ status: 'failed', points: 10 }))).toBe(false);
    expect(canCancel(rec({ status: 'running' }))).toBe(false);
  });
});
