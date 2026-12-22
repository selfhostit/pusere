<script lang="ts">
  import { onMount } from 'svelte';
  import { household } from '../../lib/household.svelte';
  import { asks } from './asks.svelte';

  // Above every screen: someone asks where you are.
  onMount(() => {
    household.start();
    asks.start();
  });
</script>

{#each asks.incoming as a (a.id)}
  <section class="request">
    <p><b>{household.name(a.from)}</b> asks where you are.</p>
    <div class="flex gap-2">
      <button
        class="btn-primary flex-1"
        disabled={asks.busy !== ''}
        onclick={() => asks.answer(a, true)}
      >
        {asks.busy === a.id ? 'Sharing…' : 'Share my location'}
      </button>
      <button
        class="btn-secondary"
        disabled={asks.busy !== ''}
        onclick={() => asks.answer(a, false)}
      >
        Not now
      </button>
    </div>
  </section>
{/each}
{#if asks.error}
  <section class="request">
    <p class="text-sm text-red-600 dark:text-red-400" role="alert">{asks.error}</p>
    <button class="btn-secondary px-3 py-2 text-sm" onclick={() => (asks.error = '')}>OK</button>
  </section>
{/if}
