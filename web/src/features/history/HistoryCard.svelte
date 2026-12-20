<script lang="ts">
  import { onMount } from 'svelte';
  import { formatDay, timeZone } from '../../lib/days';
  import { household } from '../../lib/household.svelte';
  import { errorMessage, pb } from '../../lib/pb';
  import { session } from '../../lib/session.svelte';
  import type { DayShare } from './history';

  let shares = $state<DayShare[]>([]);
  let busy = $state('');
  let error = $state('');
  let now = $state(new Date());

  const me = $derived(session.user?.id ?? '');
  const open = (s: DayShare) => s.status === 'open' && new Date(s.expires.replace(' ', 'T')) > now;
  // asks for your days, and the days you've shared
  const asked = $derived(shares.filter((s) => s.owner === me && open(s)));
  const shared = $derived(shares.filter((s) => s.owner === me && s.status === 'shared'));
  const collection = pb.collection<DayShare>('day_shares');

  onMount(() => {
    household.start();
    collection
      .getFullList({ filter: pb.filter('owner = {:me}', { me }), sort: '-day' })
      .then((s) => {
        shares = s;
        answerFromNotification();
      })
      .catch((err) => (error = errorMessage(err)));
    const unsubscribe = collection.subscribe('*', ({ action, record }) => {
      shares = shares.filter((s) => s.id !== record.id);
      if (action !== 'delete' && record.owner === me) shares = [record, ...shares];
    });
    const tick = setInterval(() => (now = new Date()), 60_000);
    return () => {
      clearInterval(tick);
      unsubscribe.then((stop) => stop());
    };
  });

  // Share or Not now on the notification opens the app with ?day-share=…&action=…
  function answerFromNotification() {
    const q = new URLSearchParams(location.search);
    const id = q.get('day-share');
    if (!id) return;
    history.replaceState(null, '', location.pathname + location.hash);
    const s = shares.find((x) => x.id === id);
    const action = q.get('action');
    if (s && open(s) && (action === 'share' || action === 'decline')) answer(s, action === 'share');
  }

  async function answer(s: DayShare, share: boolean) {
    busy = s.id;
    error = '';
    try {
      const res = await pb.send<DayShare>(`/api/app/day-shares/${s.id}/answer`, {
        method: 'POST',
        body: { share, tz: timeZone() },
      });
      shares = [res, ...shares.filter((x) => x.id !== s.id)];
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = '';
    }
  }

  async function revoke(s: DayShare) {
    busy = s.id;
    error = '';
    try {
      const res = await pb.send<DayShare>(`/api/app/day-shares/${s.id}/revoke`, { method: 'POST' });
      shares = [res, ...shares.filter((x) => x.id !== s.id)];
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = '';
    }
  }
</script>

<section class="card flex flex-col gap-3">
  <div class="flex items-center justify-between gap-3">
    <h2 class="font-semibold">History</h2>
    <a class="btn-secondary px-3 py-2 text-sm" href="#/history">Open</a>
  </div>
  <p class="text-sm text-zinc-500">
    Your route and stops for any day. Others' days, when they share one.
  </p>

  {#each asked as s (s.id)}
    <div class="flex flex-col gap-2 rounded-lg bg-brand-500/10 p-3">
      <p><b>{household.name(s.viewer)}</b> asks to see your {formatDay(s.day)}.</p>
      <div class="flex gap-2">
        <a class="btn-secondary" href={`#/history?user=${me}&day=${s.day}`}>Look first</a>
        <button class="btn-primary" disabled={busy !== ''} onclick={() => answer(s, true)}>
          Share
        </button>
        <button class="btn-secondary" disabled={busy !== ''} onclick={() => answer(s, false)}>
          Not now
        </button>
      </div>
    </div>
  {/each}

  {#if shared.length > 0}
    <details>
      <summary class="cursor-pointer text-sm">Days you've shared ({shared.length})</summary>
      <ul class="mt-2 flex flex-col gap-2">
        {#each shared as s (s.id)}
          <li class="flex items-center justify-between gap-2 text-sm">
            <span>{formatDay(s.day)} with {household.name(s.viewer)}</span>
            <button
              class="btn-secondary px-3 py-1 text-sm"
              disabled={busy !== ''}
              onclick={() => revoke(s)}
            >
              Take back
            </button>
          </li>
        {/each}
      </ul>
    </details>
  {/if}
  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
</section>
