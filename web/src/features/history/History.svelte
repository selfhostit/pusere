<script lang="ts">
  import type { Feature, FeatureCollection } from 'geojson';
  import { LngLatBounds, Marker, type GeoJSONSource, type Map as MapLibre } from 'maplibre-gl';
  import { onMount } from 'svelte';
  import { addDays, dayRange, formatDay, timeZone, today } from '../../lib/days';
  import { download } from '../../lib/download';
  import { household } from '../../lib/household.svelte';
  import MapView from '../../lib/map/Map.svelte';
  import { labelsOnMap, nearestPlace, type PlaceLabel } from '../../lib/map/places';
  import { errorMessage, pb } from '../../lib/pb';
  import { session } from '../../lib/session.svelte';
  import {
    formatDistance,
    historyFromHash,
    placeAt,
    pointAt,
    shareFor,
    type DayShare,
    type Place,
    type Track,
  } from './history';

  const me = $derived(session.user?.id ?? '');
  const fromHash = historyFromHash(location.hash);
  let person = $state(fromHash.user || session.user?.id || '');
  let day = $state(fromHash.day || today());
  let data = $state<Track | null>(null);
  let denied = $state(false);
  let loading = $state(false);
  let error = $state('');
  let busy = $state(false);
  let map = $state<MapLibre | null>(null);
  let labels = $state<PlaceLabel[]>([]);
  let places = $state<Place[]>([]);
  let shares = $state<DayShare[]>([]);
  let at = $state(0); // the slider's time, unix seconds

  const mine = $derived(person === me);
  const color = $derived(household.color(person));
  const share = $derived(shareFor(shares, person, me, day));
  let marker: Marker | undefined;

  onMount(() => {
    household.start();
    pb.collection<Place>('places')
      .getFullList()
      .then((p) => (places = p))
      .catch(() => {});
    pb.collection<DayShare>('day_shares')
      .getFullList({ filter: pb.filter('viewer = {:me}', { me }), sort: '-created' })
      .then((s) => (shares = s))
      .catch(() => {});
    const unsubscribe = pb
      .collection<DayShare>('day_shares')
      .subscribe('*', ({ action, record }) => {
        shares = shares.filter((s) => s.id !== record.id);
        if (action !== 'delete') shares = [record, ...shares];
        // the day you asked for was just shared: show it
        if (
          record.viewer === me &&
          record.owner === person &&
          record.day === day &&
          record.status === 'shared'
        ) {
          load();
        }
      });
    // a link to another day while this screen is open (Look first, a notification)
    const onHash = () => {
      const to = historyFromHash(location.hash);
      if (to.user) person = to.user;
      if (to.day) day = to.day;
    };
    addEventListener('hashchange', onHash);
    return () => {
      removeEventListener('hashchange', onHash);
      unsubscribe.then((stop) => stop());
    };
  });

  async function load() {
    loading = true;
    error = '';
    denied = false;
    const q = new URLSearchParams({ day });
    if (mine) q.set('tz', timeZone());
    else q.set('user', person);
    try {
      data = await pb.send<Track>(`/api/app/track?${q}`, {});
      at = data.track.at(-1)?.[2] ?? 0;
    } catch (err) {
      data = null;
      if ((err as { status?: number }).status === 403) denied = true;
      else error = errorMessage(err);
    } finally {
      loading = false;
    }
  }

  // load again whenever the person or day changes, and keep them in the address
  $effect(() => {
    if (!person || !day) return;
    history.replaceState(null, '', `#/history?user=${person}&day=${day}`);
    load();
  });

  type Geo = Feature | FeatureCollection;
  function setSource(m: MapLibre, id: string, data: Geo, layer: () => void) {
    const src = m.getSource(id) as GeoJSONSource | undefined;
    if (src) src.setData(data);
    else {
      m.addSource(id, { type: 'geojson', data });
      layer();
    }
  }

  // draw the route and stays
  $effect(() => {
    if (!map) return;
    const m = map;
    const coords = (data?.track ?? []).map((p) => [p[0], p[1]]);
    setSource(
      m,
      'route',
      { type: 'Feature', geometry: { type: 'LineString', coordinates: coords }, properties: {} },
      () =>
        m.addLayer({
          id: 'route',
          type: 'line',
          source: 'route',
          layout: { 'line-join': 'round', 'line-cap': 'round' },
          paint: { 'line-color': color, 'line-width': 4, 'line-opacity': 0.8 },
        }),
    );
    const stayPoints: FeatureCollection = {
      type: 'FeatureCollection',
      features: (data?.stays ?? []).map((s) => ({
        type: 'Feature',
        geometry: { type: 'Point', coordinates: [s.lon, s.lat] },
        properties: {},
      })),
    };
    setSource(m, 'stays', stayPoints, () =>
      m.addLayer({
        id: 'stays',
        type: 'circle',
        source: 'stays',
        paint: {
          'circle-radius': 7,
          'circle-color': '#fff',
          'circle-stroke-width': 3,
          'circle-stroke-color': color,
        },
      }),
    );
    m.setPaintProperty('route', 'line-color', color);
    m.setPaintProperty('stays', 'circle-stroke-color', color);
    if (coords.length > 0) {
      const bounds = new LngLatBounds();
      for (const c of coords) bounds.extend(c as [number, number]);
      m.fitBounds(bounds, { padding: 40, maxZoom: 16, animate: false });
    }
  });

  // the slider's marker
  $effect(() => {
    if (!map) return;
    const p = data ? pointAt(data.track, at) : undefined;
    if (!p) {
      marker?.remove();
      marker = undefined;
      return;
    }
    if (!marker) {
      const el = document.createElement('div');
      el.className = 'size-4 rounded-full border-2 border-white shadow';
      marker = new Marker({ element: el });
    }
    marker.getElement().style.background = color;
    marker.setLngLat([p[0], p[1]]).addTo(map);
  });

  // place names from the map's labels, once its tiles are in
  $effect(() => {
    if (!map) return;
    const m = map;
    const update = () => (labels = labelsOnMap(m));
    m.on('idle', update);
    return () => m.off('idle', update);
  });

  function stayName(s: Track['stays'][number]): string {
    return placeAt(places, s.lat, s.lon)?.name || nearestPlace(labels, s.lon, s.lat) || '';
  }

  const clock = (iso: string) =>
    new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  const sliderTime = $derived(
    at ? new Date(at * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) : '',
  );

  async function namePlace(s: Track['stays'][number]) {
    const name = prompt('Name this place, e.g. Home or Work')?.trim();
    if (!name) return;
    try {
      const p = await pb
        .collection<Place>('places')
        .create({ name, lat: s.lat, lon: s.lon, radius: 100, by: me });
      places = [...places, p];
    } catch (err) {
      error = errorMessage(err);
    }
  }

  async function askForDay() {
    busy = true;
    error = '';
    try {
      const s = await pb.send<DayShare>('/api/app/day-shares', {
        method: 'POST',
        body: { owner: person, day },
      });
      shares = [s, ...shares.filter((x) => x.id !== s.id)];
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function deleteDay() {
    if (!confirm(`Delete your history for ${formatDay(day)}? This can't be undone.`)) return;
    busy = true;
    error = '';
    try {
      const range = dayRange(day, day);
      await pb.send('/api/app/points/delete', {
        method: 'POST',
        body: { from: range.from.toISOString(), to: range.to.toISOString() },
      });
      await load();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

<main
  class="mx-auto flex max-w-md flex-col gap-4 px-4 pt-[max(1.5rem,env(safe-area-inset-top))] pb-8"
>
  <h1 class="text-2xl font-bold tracking-tight">History</h1>

  <div class="flex flex-wrap gap-2" role="group" aria-label="Whose history">
    {#each household.people as p (p.id)}
      <button
        class="rounded-full border px-3 py-1 text-sm"
        style:border-color={household.color(p.id)}
        style:background={person === p.id ? household.color(p.id) : ''}
        style:color={person === p.id ? 'white' : ''}
        aria-pressed={person === p.id}
        onclick={() => (person = p.id)}
      >
        {p.id === me ? 'You' : household.name(p.id)}
      </button>
    {/each}
  </div>

  <div class="flex items-center gap-2">
    <button
      class="btn-secondary px-3"
      aria-label="Day before"
      onclick={() => (day = addDays(day, -1))}
    >
      ‹
    </button>
    <input type="date" bind:value={day} max={today()} aria-label="Day" />
    <button
      class="btn-secondary px-3"
      aria-label="Day after"
      disabled={day >= today()}
      onclick={() => (day = addDays(day, 1))}
    >
      ›
    </button>
  </div>

  <MapView class="h-[42dvh] shrink-0 rounded-2xl" onready={(m) => (map = m)} />

  {#if loading}
    <p class="text-sm text-zinc-500">Loading…</p>
  {:else if denied}
    <section class="card flex flex-col gap-3">
      <p>
        {household.name(person)}'s history is private. Ask to see {formatDay(day)}: they choose to
        share that one day, or not.
      </p>
      {#if share?.status === 'open'}
        <p class="text-sm text-zinc-500">Asked, waiting for an answer.</p>
      {:else}
        {#if share?.status === 'declined'}<p class="text-sm text-zinc-500">
            They said not now.
          </p>{/if}
        {#if share?.status === 'revoked'}<p class="text-sm text-zinc-500">
            They took this day back.
          </p>{/if}
        <button class="btn-primary self-start" disabled={busy} onclick={askForDay}>
          Ask for this day
        </button>
      {/if}
    </section>
  {:else if data}
    {#if data.track.length === 0}
      <p class="text-sm text-zinc-500">No locations on {formatDay(day)}.</p>
    {:else}
      <label>
        <span class="flex justify-between">
          <span>{formatDay(day)}</span><span>{sliderTime} · {formatDistance(data.distance)}</span>
        </span>
        <input
          type="range"
          min={data.track[0][2]}
          max={data.track.at(-1)![2]}
          step="60"
          bind:value={at}
          aria-label="Time of day"
        />
      </label>
      <ul class="card flex flex-col gap-2">
        {#each data.stays as s (s.from)}
          {@const name = stayName(s)}
          <li class="flex items-center justify-between gap-2">
            <span>
              <span class="block text-sm text-zinc-500">{clock(s.from)}–{clock(s.to)}</span>
              <span class="block">{name || 'Somewhere'}</span>
            </span>
            {#if !placeAt(places, s.lat, s.lon)}
              <button class="btn-secondary px-3 py-1 text-sm" onclick={() => namePlace(s)}>
                Name
              </button>
            {/if}
          </li>
        {:else}
          <li class="text-sm text-zinc-500">No stops of 10 minutes or more.</li>
        {/each}
      </ul>
    {/if}
    {#if mine && data.track.length > 0}
      <button class="btn-secondary self-start" disabled={busy} onclick={deleteDay}>
        Delete this day
      </button>
    {/if}
  {/if}
  {#if error}<p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>{/if}
</main>
