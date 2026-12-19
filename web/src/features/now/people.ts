import type { RecordModel } from 'pocketbase';
import type { User } from '../../lib/pb';

/** Someone's newest location (the positions collection). */
export interface Position extends RecordModel {
  user: string;
  at: string;
  lat: number;
  lon: number;
  accuracy: number;
  battery: number;
  charging: boolean;
}

// each person's colour, by the order they joined; the first matches the brand
const colors = ['#0284c7', '#db2777', '#16a34a', '#d97706', '#7c3aed', '#0d9488'];

/** The colour that stands for this person on the map and their card. */
export function personColor(people: User[], id: string): string {
  const i = people.findIndex((p) => p.id === id);
  return colors[(i < 0 ? 0 : i) % colors.length];
}

/** The name to show: their name, or the part of their email before the @. */
export function displayName(person: User | undefined): string {
  if (!person) return 'Someone';
  return person.name || person.email.split('@')[0];
}

/** Two letters for the map marker. */
export function initials(name: string): string {
  const words = name.split(/[^\p{L}\p{N}]+/u).filter(Boolean);
  const letters = words.length > 1 ? words[0][0] + words[1][0] : (words[0] ?? '?').slice(0, 2);
  return letters.toUpperCase();
}
