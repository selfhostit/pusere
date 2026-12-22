<script lang="ts">
  import { onMount } from 'svelte';
  import { formatDay } from '../../lib/days';
  import { household } from '../../lib/household.svelte';
  import { dayShares } from './dayShares.svelte';

  onMount(() => {
    household.start();
    dayShares.start();
  });
</script>

{#if dayShares.shared.length > 0}
  <section class="card flex flex-col gap-3">
    <h2 class="font-semibold">Days you've shared</h2>
    <ul class="flex flex-col gap-2">
      {#each dayShares.shared as s (s.id)}
        <li class="flex items-center justify-between gap-2 text-sm">
          <span>{formatDay(s.day)} with {household.name(s.viewer)}</span>
          <button
            class="btn-secondary px-3 py-1 text-sm"
            disabled={dayShares.busy}
            onclick={() => dayShares.revoke(s)}
          >
            Take back
          </button>
        </li>
      {/each}
    </ul>
  </section>
{/if}
