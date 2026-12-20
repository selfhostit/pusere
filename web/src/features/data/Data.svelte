<script lang="ts">
  import { timeZone, today } from '../../lib/days';
  import { download } from '../../lib/download';
  import { household } from '../../lib/household.svelte';
  import { errorMessage, pb } from '../../lib/pb';
  import { session } from '../../lib/session.svelte';
  import Import from './Import.svelte';

  let format = $state('gpx');
  let from = $state(today());
  let to = $state(today());
  let busy = $state(false);
  let error = $state('');

  const me = $derived(household.person(session.user?.id ?? '') ?? session.user);

  async function run(f: () => Promise<unknown>) {
    busy = true;
    error = '';
    try {
      await f();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  function exportRange(e: SubmitEvent) {
    e.preventDefault();
    if (to < from) {
      error = 'The last day is before the first.';
      return;
    }
    run(() => download('/api/app/export', { format, from, to, tz: timeZone() }));
  }
</script>

<section class="card flex flex-col gap-4">
  <h2 class="font-semibold">Your data</h2>

  <form class="flex flex-col gap-2" onsubmit={exportRange}>
    <span>Export days of your history</span>
    <div class="flex gap-2">
      <label class="flex-1">
        From <input type="date" bind:value={from} max={today()} required />
      </label>
      <label class="flex-1">To <input type="date" bind:value={to} max={today()} required /></label>
    </div>
    <div class="flex gap-2">
      <select bind:value={format} aria-label="Format">
        <option value="gpx">GPX (maps and GIS)</option>
        <option value="geojson">GeoJSON</option>
        <option value="csv">CSV (spreadsheet)</option>
      </select>
      <button class="btn-secondary shrink-0" disabled={busy}>Export</button>
    </div>
  </form>

  <div class="flex flex-col gap-2">
    <span>Everything, in one zip</span>
    <p class="text-sm text-zinc-500">
      All your points as GeoJSON, CSV and GPX per year, the household's places, and a README
      explaining the fields. Pusere can import it again.
    </p>
    <button
      class="btn-secondary self-start"
      disabled={busy}
      onclick={() => run(() => download('/api/app/export.zip'))}
    >
      Download all my data
    </button>
  </div>

  <Import />

  {#if me}
    <label class="flex-row items-center gap-2 font-normal">
      <input
        type="checkbox"
        checked={me.monthly_export ?? false}
        disabled={busy}
        onchange={(e) => {
          const checked = e.currentTarget.checked;
          run(() => pb.collection('users').update(me.id, { monthly_export: checked }));
        }}
      />
      Each month, save last month's zip on the server (pb_data/exports), for your backups
    </label>
  {/if}

  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
</section>
