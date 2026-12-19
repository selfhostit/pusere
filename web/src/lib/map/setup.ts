import { addProtocol, setWorkerUrl, type LngLatBoundsLike } from 'maplibre-gl';
// MapLibre's worker, served by Pusere: the page's security policy allows no other scripts
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
import { PMTiles, Protocol } from 'pmtiles';
import type { MapFiles } from './style';

setWorkerUrl(workerUrl);
addProtocol('pmtiles', new Protocol().tile);

async function exists(path: string): Promise<boolean> {
  try {
    const res = await fetch(path, { method: 'HEAD' });
    return res.ok;
  } catch {
    return false;
  }
}

/** Which map files the server has (see deploy/get-map.sh). */
export async function availableFiles(): Promise<MapFiles> {
  const [world, area] = await Promise.all([
    exists('/maps/world.pmtiles'),
    exists('/maps/area.pmtiles'),
  ]);
  return { world, area };
}

/** The bounds of the downloaded area, to open the map on it. */
export async function areaBounds(origin: string): Promise<LngLatBoundsLike | null> {
  try {
    const h = await new PMTiles(`${origin}/maps/area.pmtiles`).getHeader();
    return [
      [h.minLon, h.minLat],
      [h.maxLon, h.maxLat],
    ];
  } catch {
    return null;
  }
}
