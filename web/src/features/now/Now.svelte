<script lang="ts">
  import { LngLatBounds, Marker, type Map as MapLibre } from 'maplibre-gl';
  import { onMount, type Component } from 'svelte';
  import MapView from '../../lib/map/Map.svelte';
  import { labelsOnMap, nearestPlace } from '../../lib/map/places';
  import { SHOW_PERSON } from '../../lib/events';
  import { household, initials, isPaused } from '../../lib/household.svelte';
  import { errorMessage, pb } from '../../lib/pb';
  import { session } from '../../lib/session.svelte';
  import { clock, isStale, lastSeen } from '../../lib/time';
  import { onShown } from '../../lib/shown';
  import { isOlderFix, lastContact, type Position } from './position';

  let { personActions = [] }: { personActions?: Component<{ person: string }>[] } = $props();

  const people = $derived(household.people);
  let positions = $state<Position[]>([]);
  let map = $state<MapLibre | null>(null);
  let places = $state<Record<string, string>>({});
  let now = $state(new Date());
  let error = $state('');

  const markers: Record<string, Marker> = {};
  const positionsOf = pb.collection<Position>('positions');

  // a paused person's last place is never shown, even if it was loaded before they paused
  const visible = $derived(
    positions.filter(
      (p) => p.user === session.user?.id || !isPaused(household.person(p.user), now),
    ),
  );

  // everyone has a card: the signed-in person first, then the others as they joined
  const cards = $derived(
    people
      .map((p) => ({
        id: p.id,
        me: p.id === session.user?.id,
        name: household.name(p.id),
        paused: isPaused(p, now),
        position: visible.find((v) => v.user === p.id),
      }))
      .sort((a, b) => Number(b.me) - Number(a.me)),
  );

  onMount(() => {
    household.start();
    const load = () =>
      positionsOf
        .getFullList({ requestKey: null })
        .then((p) => {
          positions = p;
          now = new Date();
          error = '';
        })
        .catch((err) => (error = errorMessage(err)));
    load();
    const stopShown = onShown(load);
    // new locations arrive here as the phones report them
    const unsubscribe = positionsOf.subscribe('*', ({ action, record }) => {
      positions = positions.filter((p) => p.id !== record.id);
      if (action !== 'delete') positions = [...positions, record];
    });
    const tick = setInterval(() => (now = new Date()), 30_000);
    const onShow = (e: Event) => {
      const p = visible.find((p) => p.user === (e as CustomEvent<string>).detail);
      if (p) show(p);
    };
    addEventListener(SHOW_PERSON, onShow);
    return () => {
      clearInterval(tick);
      stopShown();
      removeEventListener(SHOW_PERSON, onShow);
      unsubscribe.then((stop) => stop());
    };
  });

  function markerElement(p: Position): HTMLElement {
    const el = document.createElement('div');
    el.className =
      'flex size-9 items-center justify-center rounded-full border-2 border-white text-xs font-bold text-white shadow';
    el.style.background = household.color(p.user);
    el.textContent = initials(household.name(p.user));
    el.setAttribute('aria-label', household.name(p.user));
    return el;
  }

  // keep one marker per person where they are, and fit everyone in view the first time
  let fitted = false;
  $effect(() => {
    if (!map || people.length === 0) return;
    for (const user of Object.keys(markers)) {
      if (!visible.some((p) => p.user === user)) {
        markers[user].remove();
        delete markers[user];
      }
    }
    for (const p of visible) {
      markers[p.user] ??= new Marker({ element: markerElement(p) })
        .setLngLat([p.lon, p.lat])
        .addTo(map);
      markers[p.user].setLngLat([p.lon, p.lat]);
      markers[p.user].getElement().style.opacity = isStale(lastContact(p), now) ? '0.5' : '1';
    }
    if (!fitted && visible.length > 0) {
      fitted = true;
      const bounds = new LngLatBounds();
      for (const p of visible) bounds.extend([p.lon, p.lat]);
      map.fitBounds(bounds, { padding: 60, maxZoom: 15, animate: false });
    }
  });

  // name the places people are at, from the labels in the tiles the map has loaded
  $effect(() => {
    if (!map) return;
    const m = map;
    const update = () => {
      const labels = labelsOnMap(m);
      const named: Record<string, string> = {};
      for (const p of visible) named[p.user] = nearestPlace(labels, p.lon, p.lat);
      places = named;
    };
    update();
    m.on('idle', update);
    return () => m.off('idle', update);
  });

  // tapping a card follows that person: the map stays on them as they move, until
  // you move the map yourself
  let following = $state('');

  function show(p: Position) {
    following = p.user;
    map?.flyTo({ center: [p.lon, p.lat], zoom: Math.max(map.getZoom(), 15) });
  }

  $effect(() => {
    if (!map) return;
    const m = map;
    const stop = () => (following = '');
    m.on('dragstart', stop);
    return () => m.off('dragstart', stop);
  });

  $effect(() => {
    const p = visible.find((p) => p.user === following);
    if (p && map && !map.isMoving()) map.easeTo({ center: [p.lon, p.lat] });
  });
</script>

{#snippet details(p: Position)}
  {@const contact = lastContact(p)}
  {#if isStale(contact, now)}
    <span class="block text-sm text-amber-700 dark:text-amber-400">
      Last seen {clock(contact)}: the phone may have stopped reporting
    </span>
  {:else}
    <span class="block text-sm text-zinc-500 dark:text-zinc-400">
      {lastSeen(contact, now)}{#if isOlderFix(p)}{' '}· location from {clock(
          p.at,
        )}{/if}{#if p.battery >= 0}{' '}· {p.battery}%{p.charging
          ? ', charging'
          : ''}{/if}{#if p.accuracy > 0}{' '}· within {Math.round(p.accuracy)} m{/if}
    </span>
  {/if}
{/snippet}

<main class="flex h-full flex-col">
  <h1 class="sr-only">Now</h1>
  <MapView class="now-map min-h-0 flex-1" onready={(m) => (map = m)} />

  <!-- everyone, on a sheet over the map's lower edge -->
  <section
    class="relative z-10 -mt-4 max-h-[45dvh] shrink-0 overflow-y-auto rounded-t-2xl bg-white shadow-[0_-2px_12px_rgb(0_0_0/0.12)] dark:bg-zinc-950"
    aria-label="Everyone"
  >
    {#if error}
      <p class="px-4 pt-3 text-center text-sm text-red-600 dark:text-red-400" role="alert">
        {error}
      </p>
    {/if}
    <ul class="mx-auto flex max-w-md flex-col px-2 py-2">
      {#each cards as c (c.id)}
        {@const p = c.position}
        <li class="flex items-center gap-2">
          <button
            class="flex min-w-0 flex-1 items-center gap-3 rounded-xl p-2 text-left enabled:hover:bg-zinc-100 dark:enabled:hover:bg-zinc-900"
            disabled={!p}
            onclick={() => p && show(p)}
          >
            <span
              class="flex size-10 shrink-0 items-center justify-center rounded-full text-sm font-bold text-white"
              style:background={p ? household.color(c.id) : 'var(--color-zinc-500)'}
            >
              {initials(c.name)}
            </span>
            <span class="min-w-0 flex-1">
              <span class="block font-medium">
                {c.me ? 'You' : c.name}{#if following === c.id}{' '}<span
                    class="text-xs font-normal text-brand-600 dark:text-brand-400"
                  >
                    · following
                  </span>{/if}{#if places[c.id]}{' '}<span
                    class="font-normal text-zinc-500 dark:text-zinc-400"
                  >
                    · {places[c.id]}
                  </span>{/if}
              </span>
              {#if p}{@render details(p)}{/if}
              {#if c.paused}
                <span class="block text-sm text-zinc-500 dark:text-zinc-400">
                  {c.me ? "Paused: others don't see where you are" : 'Paused sharing'}
                </span>
              {:else if !p}
                <span class="block text-sm text-zinc-500 dark:text-zinc-400">No location yet</span>
              {/if}
            </span>
          </button>
          {#if c.me}
            {#if !p}
              <a class="btn-primary shrink-0 px-4 py-2 text-sm" href="#/settings">Add your phone</a>
            {/if}
          {:else}
            {#each personActions as Action, i (i)}
              <Action person={c.id} />
            {/each}
          {/if}
        </li>
      {/each}
    </ul>
  </section>
</main>

<style>
  /* keep the map's credit and buttons clear of the sheet and the phone's status bar */
  :global(.now-map .maplibregl-ctrl-bottom-right) {
    bottom: 1rem;
  }
  :global(.now-map .maplibregl-ctrl-top-right) {
    top: env(safe-area-inset-top);
  }
</style>
