// Pusere's features (see CLAUDE.md): each is a folder here, with its backend in
// backend/app/<feature>.go. The home screen shows their cards in this order;
// removing a feature removes its line.
import Phones from './phones/Phones.svelte';

export const cards = [Phones];
