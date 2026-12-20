<script lang="ts">
  import { onMount } from 'svelte';
  import { household, isPaused } from '../../lib/household.svelte';
  import { errorMessage, pb } from '../../lib/pb';
  import { session } from '../../lib/session.svelte';
  import { dayRange } from '../../lib/days';
  import { pausedText, pauseUntil, type PauseFor } from './pause';

  const keepChoices = [
    { days: 0, label: 'Forever' },
    { days: 730, label: '2 years' },
    { days: 365, label: '1 year' },
    { days: 30, label: '30 days' },
  ];

  let now = $state(new Date());
  let busy = $state(false);
  let error = $state('');
  let done = $state('');
  let from = $state('');
  let to = $state('');

  const me = $derived(household.person(session.user?.id ?? '') ?? session.user);
  const paused = $derived(isPaused(me ?? undefined, now));

  onMount(() => {
    household.start();
    const tick = setInterval(() => (now = new Date()), 30_000);
    return () => clearInterval(tick);
  });

  async function save(fields: Record<string, unknown>) {
    if (!me) return;
    busy = true;
    error = '';
    done = '';
    try {
      await pb.collection('users').update(me.id, fields);
      now = new Date();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  function pause(choice: PauseFor) {
    save({ paused_until: pauseUntil(choice) });
  }

  function keep(e: Event) {
    const days = Number((e.target as HTMLSelectElement).value);
    const label = keepChoices.find((c) => c.days === days)?.label.toLowerCase();
    if (
      days > 0 &&
      !confirm(`Points older than ${label} are deleted tonight, for good. Continue?`)
    ) {
      (e.target as HTMLSelectElement).value = String(me?.keep_days ?? 0);
      return;
    }
    save({ keep_days: days });
  }

  async function deleteRange(e: SubmitEvent) {
    e.preventDefault();
    if (!from || !to || to < from) {
      error = 'Choose the first and last day.';
      return;
    }
    const days = from === to ? from : `${from} to ${to}`;
    if (!confirm(`Delete your history for ${days}? This can't be undone.`)) return;
    busy = true;
    error = '';
    done = '';
    try {
      const range = dayRange(from, to);
      const res = await pb.send<{ deleted: number }>('/api/app/points/delete', {
        method: 'POST',
        body: { from: range.from.toISOString(), to: range.to.toISOString() },
      });
      done = `Deleted ${res.deleted} ${res.deleted === 1 ? 'point' : 'points'}.`;
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

{#if me}
  <section class="card flex flex-col gap-4">
    <h2 class="font-semibold">Privacy</h2>

    <div class="flex flex-col gap-2">
      {#if paused}
        <p>
          <b>Paused</b>
          {pausedText(me.paused_until ?? '', now)}. Others see "Paused", not where you are.
        </p>
        <button
          class="btn-primary self-start"
          disabled={busy}
          onclick={() => save({ paused_until: '' })}
        >
          Share again
        </button>
      {:else}
        <p>Others in this household see where you are now. Pause sharing:</p>
        <div class="flex flex-wrap gap-2">
          <button class="btn-secondary" disabled={busy} onclick={() => pause('hour')}>
            1 hour
          </button>
          <button class="btn-secondary" disabled={busy} onclick={() => pause('tomorrow')}>
            Until tomorrow
          </button>
          <button class="btn-secondary" disabled={busy} onclick={() => pause('off')}>
            Until I turn it back on
          </button>
        </div>
      {/if}
      <label class="flex-row items-center gap-2 font-normal">
        <input
          type="checkbox"
          checked={me.pause_recording ?? false}
          disabled={busy}
          onchange={(e) => save({ pause_recording: e.currentTarget.checked })}
        />
        While paused, don't keep my history either
      </label>
    </div>

    <p class="text-sm text-zinc-500">
      Your history is yours: others never browse it. They can ask for one day, which you share or
      not.
    </p>

    <label class="flex flex-col gap-1">
      <span>Keep my history for</span>
      <select value={me.keep_days ?? 0} disabled={busy} onchange={keep}>
        {#each keepChoices as c (c.days)}
          <option value={c.days}>{c.label}</option>
        {/each}
      </select>
    </label>

    <form class="flex flex-col gap-2" onsubmit={deleteRange}>
      <span>Delete my history</span>
      <div class="flex gap-2">
        <label class="flex flex-1 flex-col text-sm">
          From <input type="date" bind:value={from} required />
        </label>
        <label class="flex flex-1 flex-col text-sm">
          To <input type="date" bind:value={to} required />
        </label>
      </div>
      <button class="btn-secondary self-start" disabled={busy}>Delete these days</button>
    </form>

    {#if done}<p class="text-sm" role="status">{done}</p>{/if}
    {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
  </section>
{/if}
