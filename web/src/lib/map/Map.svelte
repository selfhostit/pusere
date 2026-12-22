<script lang="ts">
  import 'maplibre-gl/dist/maplibre-gl.css';
  import { AttributionControl, Map, NavigationControl } from 'maplibre-gl';
  import { onMount } from 'svelte';
  import { areaBounds, availableFiles } from './setup';
  import { mapLanguage, mapStyle, type MapFiles } from './style';

  // The one map every screen uses; screens draw on it through onready.
  let {
    onready,
    class: size = 'h-80 rounded-2xl',
  }: { onready?: (map: Map) => void; class?: string } = $props();

  let container: HTMLDivElement;
  let files = $state<MapFiles | null>(null);

  onMount(() => {
    let map: Map | undefined;
    let stopped = false;
    (async () => {
      files = await availableFiles();
      if (stopped || (!files.area && !files.world)) return;
      const origin = location.origin;
      const dark = matchMedia('(prefers-color-scheme: dark)').matches;
      map = new Map({
        container,
        style: mapStyle(origin, files, dark, mapLanguage(navigator.language)),
        center: [0, 20],
        zoom: 1,
        attributionControl: false,
      });
      map.addControl(new AttributionControl({ compact: true }));
      map.addControl(new NavigationControl({ showCompass: false }));
      if (files.area) {
        const bounds = await areaBounds(origin);
        if (bounds && !stopped) map.fitBounds(bounds, { animate: false, padding: 16 });
      }
      map.once('load', () => onready?.(map!));
    })();
    return () => {
      stopped = true;
      map?.remove();
    };
  });
</script>

<div class="relative overflow-hidden bg-zinc-100 dark:bg-zinc-900 {size}">
  <!-- important: MapLibre's own "position: relative" would win, and leave no height -->
  <div bind:this={container} class="absolute! inset-0"></div>
  {#if files && !files.area && !files.world}
    <p
      class="absolute inset-0 flex items-center justify-center p-6 text-center text-sm text-zinc-500"
    >
      No map yet. On the server, set PUSERE_MAP_BBOX in .env and run deploy/get-map.sh.
    </p>
  {/if}
</div>

<style>
  /* MapLibre's buttons and credit are only made for light mode */
  @media (prefers-color-scheme: dark) {
    :global(.maplibregl-ctrl-group),
    :global(.maplibregl-ctrl-attrib) {
      filter: invert(0.9) hue-rotate(180deg);
    }
  }
</style>
