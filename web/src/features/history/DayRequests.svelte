<script lang="ts">
  import { onMount } from 'svelte';
  import { formatDay } from '../../lib/days';
  import { household } from '../../lib/household.svelte';
  import { session } from '../../lib/session.svelte';
  import { dayShares } from './dayShares.svelte';

  // Above every screen: someone asks to see one day of your history.
  onMount(() => {
    household.start();
    dayShares.start();
  });
</script>

{#each dayShares.asked as s (s.id)}
  <section class="request">
    <p><b>{household.name(s.viewer)}</b> asks to see your {formatDay(s.day)}.</p>
    <div class="flex flex-wrap gap-2">
      <button
        class="btn-primary flex-1"
        disabled={dayShares.busy}
        onclick={() => dayShares.answer(s, true)}
      >
        Share
      </button>
      <button
        class="btn-secondary"
        disabled={dayShares.busy}
        onclick={() => dayShares.answer(s, false)}
      >
        Not now
      </button>
      <a class="btn-secondary" href={`#/history?user=${session.user?.id}&day=${s.day}`}>
        Look first
      </a>
    </div>
  </section>
{/each}
{#if dayShares.error}
  <section class="request">
    <p class="text-sm text-red-600 dark:text-red-400" role="alert">{dayShares.error}</p>
    <button class="btn-secondary px-3 py-2 text-sm" onclick={() => (dayShares.error = '')}>
      OK
    </button>
  </section>
{/if}
