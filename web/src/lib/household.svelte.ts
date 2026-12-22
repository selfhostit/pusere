// Everyone in the household (the users collection), loaded once and kept current,
// with the name, colour and initials each feature shows them with.
import { pb, type User } from './pb';
import { onShown } from './shown';

class Household {
  people = $state<User[]>([]);
  #started = false;

  /** Loads everyone and follows changes; safe to call from every component. */
  start() {
    if (this.#started) return;
    this.#started = true;
    const users = pb.collection<User>('users');
    const load = () =>
      users.getFullList({ sort: 'created', requestKey: null }).then((u) => (this.people = u));
    load().catch(() => (this.#started = false));
    onShown(() => load().catch(() => {}));
    users.subscribe('*', ({ action, record }) => {
      const i = this.people.findIndex((p) => p.id === record.id);
      if (action === 'delete') this.people = this.people.filter((p) => p.id !== record.id);
      else if (i >= 0) this.people[i] = record;
      else this.people = [...this.people, record];
    });
  }

  person(id: string): User | undefined {
    return this.people.find((p) => p.id === id);
  }

  name(id: string): string {
    return displayName(this.person(id));
  }

  color(id: string): string {
    return personColor(this.people, id);
  }
}

/** Whether someone has paused sharing their location (paused_until is in the future). */
export function isPaused(person: User | undefined, now: Date = new Date()): boolean {
  const until = person?.paused_until;
  return !!until && new Date(until.replace(' ', 'T')) > now;
}

export const household = new Household();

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
