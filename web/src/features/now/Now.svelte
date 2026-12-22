<script lang="ts">
  import { LngLatBounds, Marker, type Map as MapLibre } from 'maplibre-gl';
  import { onMount } from 'svelte';
  import MapView from '../../lib/map/Map.svelte';
  import { labelsOnMap, nearestPlace } from '../../lib/map/places';
  import { SHOW_PERSON } from '../../lib/events';
  import { household, initials, isPaused } from '../../lib/household.svelte';
  import { errorMessage, pb } from '../../lib/pb';
  import { session } from '../../lib/session.svelte';
  import { clock, isStale, lastSeen } from '../../lib/time';
  import { onShown } from '../../lib/shown';
  import { isOlderFix, lastContact, type Position } from './position';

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
  const paused = $derived(
    household.people.filter((p) => p.id !== session.user?.id && isPaused(p, now)),
  );

  // the signed-in person first, then the others as they joined
  const cards = $derived(
    [...visible].sort(
      (a, b) =>
        Number(b.user === session.user?.id) - Number(a.user === session.user?.id) ||
        people.findIndex((p) => p.id === a.user) - people.findIndex((p) => p.id === b.user),
    ),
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

<section class="card flex flex-col gap-3">
  <h2 class="font-semibold">Now</h2>
  <MapView onready={(m) => (map = m)} />
  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
  <ul class="flex flex-col gap-2">
    {#each cards as p (p.id)}
      {@const name = household.name(p.user)}
      {@const contact = lastContact(p)}
      {@const stale = isStale(contact, now)}
      <li>
        <button
          class="flex w-full items-center gap-3 rounded-lg p-2 text-left hover:bg-zinc-50 dark:hover:bg-zinc-900"
          onclick={() => show(p)}
        >
          <span
            class="flex size-9 shrink-0 items-center justify-center rounded-full text-xs font-bold text-white"
            style:background={household.color(p.user)}
          >
            {initials(name)}
          </span>
          <span class="flex-1">
            <span class="block font-medium">
              {p.user === session.user?.id ? 'You' : name}{#if following === p.user}
                <span class="text-xs font-normal text-brand-600">
                  · following
                </span>{/if}{#if places[p.user]}
                <span class="font-normal text-zinc-500"> · {places[p.user]}</span>{/if}
            </span>
            {#if stale}
              <span class="block text-sm text-amber-700 dark:text-amber-400">
                Last seen {clock(contact)}: the phone may have stopped reporting
              </span>
            {:else}
              <span class="block text-sm text-zinc-500">
                {lastSeen(contact, now)}{#if isOlderFix(p)}{' '}· location from {clock(
                    p.at,
                  )}{/if}{#if p.battery >= 0}{' '}· {p.battery}%{p.charging
                    ? ', charging'
                    : ''}{/if}{#if p.accuracy > 0}{' '}· within {Math.round(p.accuracy)} m{/if}
              </span>
            {/if}
          </span>
        </button>
      </li>
    {/each}
    {#each paused as p (p.id)}
      <li class="flex items-center gap-3 p-2">
        <span
          class="flex size-9 shrink-0 items-center justify-center rounded-full bg-zinc-400 text-xs font-bold text-white"
        >
          {initials(household.name(p.id))}
        </span>
        <span>
          <span class="block font-medium">{household.name(p.id)}</span>
          <span class="block text-sm text-zinc-500">Paused sharing</span>
        </span>
      </li>
    {/each}
    {#if cards.length === 0 && paused.length === 0}
      <li class="text-sm text-zinc-500">
        No locations yet. Add a phone below; it shows up here once OwnTracks reports.
      </li>
    {/if}
  </ul>
</section>
