// Pusere's features (see CLAUDE.md): each is a folder here, with its backend in
// backend/app/<feature>.go. The lists below say where each one shows up; removing a
// feature removes its lines.
import type { Component } from 'svelte';
import AskButton from './ask/AskButton.svelte';
import AskRequests from './ask/AskRequests.svelte';
import Data from './data/Data.svelte';
import DayRequests from './history/DayRequests.svelte';
import SharedDays from './history/SharedDays.svelte';
import Phones from './phones/Phones.svelte';
import Privacy from './privacy/Privacy.svelte';

/**
 * Screens by address, like #/history (the part before any ?). The ones with a map load
 * when they're first opened, so signing in and Settings don't wait for the map's code.
 * Each takes the props it wants of what components/Shell.svelte gives them.
 */
export const screens: Record<string, () => Promise<{ default: Component<any> }>> = {
  '#/': () => import('./now/Now.svelte'),
  '#/history': () => import('./history/History.svelte'),
};

/** Questions from others that wait for an answer, above every screen. */
export const requests: Component[] = [AskRequests, DayRequests];

/** What you can do from someone else's card on Now. */
export const personActions: Component<{ person: string }>[] = [AskButton];

/** The sections of the Settings screen, in this order. */
export const settings: Component[] = [Phones, Privacy, SharedDays, Data];
