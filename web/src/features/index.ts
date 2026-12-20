// Pusere's features (see CLAUDE.md): each is a folder here, with its backend in
// backend/app/<feature>.go. The home screen shows their cards in this order, and
// screens open at their address; removing a feature removes its lines.
import type { Component } from 'svelte';
import Ask from './ask/Ask.svelte';
import Data from './data/Data.svelte';
import History from './history/History.svelte';
import HistoryCard from './history/HistoryCard.svelte';
import Now from './now/Now.svelte';
import Phones from './phones/Phones.svelte';
import Privacy from './privacy/Privacy.svelte';

export const cards: Component[] = [Now, Ask, HistoryCard, Privacy, Data, Phones];

/** Screens by address, like #/history (the part before any ?). */
export const screens: Record<string, Component> = {
  '#/history': History,
};
