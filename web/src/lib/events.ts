// Features don't import each other: one tells the others something with an event
// on window, and whoever cares listens.

/** Asks the Now map to show this person (e.g. after they shared their location). */
export const SHOW_PERSON = 'pusere:show-person';

export function showPerson(user: string) {
  dispatchEvent(new CustomEvent(SHOW_PERSON, { detail: user }));
}
