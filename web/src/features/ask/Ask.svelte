<script lang="ts">
  import { onMount } from 'svelte';
  import { showPerson } from '../../lib/events';
  import { household } from '../../lib/household.svelte';
  import { locate } from '../../lib/locate';
  import { errorMessage, pb } from '../../lib/pb';
  import { onShown } from '../../lib/shown';
  import { session } from '../../lib/session.svelte';
  import { askFromUrl, askStatus, isOpen, latest, type Ask } from './asks';

  let asks = $state<Ask[]>([]);
  let now = $state(new Date());
  let busy = $state('');
  let error = $state('');

  const me = $derived(session.user?.id ?? '');
  const others = $derived(household.people.filter((p) => p.id !== me));
  const incoming = $derived(asks.filter((a) => a.to === me && isOpen(a, now)));
  const collection = pb.collection<Ask>('asks');

  onMount(() => {
    household.start();
    const load = () => {
      const since = new Date(Date.now() - 24 * 3600 * 1000).toISOString().replace('T', ' ');
      return collection
        .getFullList({
          filter: pb.filter('created >= {:since}', { since }),
          sort: '-created',
          requestKey: null,
        })
        .then((a) => {
          asks = a;
          now = new Date();
        });
    };
    load()
      .then(answerFromNotification)
      .catch((err) => (error = errorMessage(err)));
    const stopShown = onShown(() => load().catch(() => {}));
    const unsubscribe = collection.subscribe('*', ({ action, record }) => {
      const before = asks.find((a) => a.id === record.id);
      asks = asks.filter((a) => a.id !== record.id);
      if (action !== 'delete') asks = [record, ...asks];
      // your ask was answered with a location: show them on the map
      if (record.from === me && record.status === 'shared' && before?.status === 'open') {
        showPerson(record.to);
      }
    });
    const tick = setInterval(() => (now = new Date()), 30_000);
    return () => {
      clearInterval(tick);
      stopShown();
      unsubscribe.then((stop) => stop());
    };
  });

  // a tap on Share or Not now in the notification opens the app with ?ask=…&action=…
  function answerFromNotification() {
    const fromUrl = askFromUrl(location.search);
    if (!fromUrl) return;
    history.replaceState(null, '', location.pathname + location.hash);
    const ask = asks.find((a) => a.id === fromUrl.id);
    if (!ask || !isOpen(ask)) return;
    if (fromUrl.action === 'share') answer(ask, true);
    else if (fromUrl.action === 'decline') answer(ask, false);
  }

  async function ask(to: string) {
    busy = to;
    error = '';
    try {
      const a = await pb.send<Ask>('/api/app/asks', { method: 'POST', body: { to } });
      asks = [a, ...asks.filter((x) => x.id !== a.id)];
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = '';
    }
  }

  async function answer(a: Ask, share: boolean) {
    busy = a.id;
    error = '';
    try {
      const body = share ? { share, ...(await locate()) } : { share };
      const answered = await pb.send<Ask>(`/api/app/asks/${a.id}/answer`, { method: 'POST', body });
      asks = [answered, ...asks.filter((x) => x.id !== a.id)];
    } catch (err) {
      error = err instanceof Error && !('status' in err) ? err.message : errorMessage(err);
    } finally {
      busy = '';
    }
  }
</script>

{#if others.length > 0}
  <section class="card flex flex-col gap-3">
    <h2 class="font-semibold">Ask</h2>
    {#each incoming as a (a.id)}
      <div class="flex flex-col gap-2 rounded-lg bg-brand-500/10 p-3">
        <p><b>{household.name(a.from)}</b> asks where you are.</p>
        <div class="flex gap-2">
          <button class="btn-primary" disabled={busy !== ''} onclick={() => answer(a, true)}>
            {busy === a.id ? 'Sharing…' : 'Share my location'}
          </button>
          <button class="btn-secondary" disabled={busy !== ''} onclick={() => answer(a, false)}>
            Not now
          </button>
        </div>
      </div>
    {/each}
    <ul class="flex flex-col gap-2">
      {#each others as p (p.id)}
        {@const last = latest(asks, me, p.id)}
        <li class="flex items-center justify-between gap-3">
          <span>
            <span class="block font-medium">{household.name(p.id)}</span>
            {#if last}<span class="block text-sm text-zinc-500">{askStatus(last, now)}</span>{/if}
          </span>
          <button
            class="btn-secondary shrink-0"
            disabled={busy !== '' || (last && isOpen(last, now))}
            onclick={() => ask(p.id)}
          >
            {busy === p.id ? 'Asking…' : 'Ask'}
          </button>
        </li>
      {/each}
    </ul>
    <p class="text-sm text-zinc-500">
      They get a notification and choose to share one fresh location, or not. An ask closes after 15
      minutes.
    </p>
    {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
  </section>
{/if}
