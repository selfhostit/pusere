import type { RecordModel } from 'pocketbase';

export interface ImportRecord extends RecordModel {
  file_name: string;
  status: 'reading' | 'preview' | 'running' | 'done' | 'failed' | 'undone';
  format: string;
  points: number;
  visits: number;
  first: string;
  last: string;
  progress: number;
  added_points: number;
  added_visits: number;
  error: string;
}

const day = (s: string) => new Date(s.replace(' ', 'T')).toLocaleDateString();
const count = (n: number) => (n ?? 0).toLocaleString();

/** What the file holds, shown before the person confirms. */
export function previewText(i: ImportRecord): string {
  return `${day(i.first)} to ${day(i.last)}, ${count(i.points)} points, ${count(i.visits)} visits`;
}

/** What an import added, once it is done. */
export function addedText(i: ImportRecord): string {
  return `Added ${count(i.added_points)} points and ${count(i.added_visits)} visits`;
}

/** The question before an undo. */
export function undoQuestion(i: ImportRecord): string {
  return `Delete the ${count(i.added_points)} points and ${count(i.added_visits)} visits this import added?`;
}

/** The progress of a running import, 0 to 100. */
export function percent(i: ImportRecord): number {
  return Math.min(100, Math.max(0, Math.round(i.progress ?? 0)));
}

/** One line about where an import stands. */
export function importStatus(i: ImportRecord): string {
  switch (i.status) {
    case 'reading':
      return 'Reading the file…';
    case 'preview':
      return previewText(i);
    case 'running':
      return `Importing… ${percent(i)}%`;
    case 'done':
      return addedText(i);
    case 'failed':
      return i.error || 'The import failed.';
    default:
      return 'Undone';
  }
}

/**
 * Whether an import can be undone: once done, or when it failed after the preview
 * (it may have saved some points). The server has the same rule (imported in imports.go).
 */
export function canUndo(i: ImportRecord): boolean {
  return i.status === 'done' || (i.status === 'failed' && (i.points ?? 0) + (i.visits ?? 0) > 0);
}

/** Whether an import can be cancelled (and its record removed). */
export function canCancel(i: ImportRecord): boolean {
  return i.status === 'preview' || (i.status === 'failed' && !canUndo(i));
}
