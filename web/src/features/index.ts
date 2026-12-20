// Pusere's features (see CLAUDE.md): each is a folder here, with its backend in
// backend/app/<feature>.go. The home screen shows their cards in this order;
// removing a feature removes its line.
import Ask from './ask/Ask.svelte';
import Now from './now/Now.svelte';
import Phones from './phones/Phones.svelte';
import Privacy from './privacy/Privacy.svelte';

export const cards = [Now, Ask, Privacy, Phones];
