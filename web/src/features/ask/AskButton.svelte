<script lang="ts">
  import { onMount } from 'svelte';
  import { household } from '../../lib/household.svelte';
  import { askStatus, isOpen } from './asks';
  import { asks } from './asks.svelte';

  // On someone's card: asks them for one fresh location.
  let { person }: { person: string } = $props();

  const last = $derived(asks.mine(person));
  const waiting = $derived(!!last && isOpen(last, asks.now));

  onMount(() => asks.start());
</script>

<div class="flex max-w-32 shrink-0 flex-col items-end gap-1">
  <button
    class="btn-secondary px-4 py-2 text-sm"
    disabled={asks.busy !== '' || waiting}
    aria-label="Ask {household.name(person)} where they are"
    onclick={() => asks.ask(person)}
  >
    {asks.busy === person ? 'Asking…' : waiting ? 'Asked' : 'Ask'}
  </button>
  {#if last}
    <span class="text-right text-xs text-zinc-500 dark:text-zinc-400" role="status">
      {askStatus(last, asks.now)}
    </span>
  {/if}
</div>
