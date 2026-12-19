// Place names for a position, read from the map's own labels (the "places" layer
// of the tiles Pusere serves), so no address lookup leaves the server.

import type { Map } from 'maplibre-gl';

export interface PlaceLabel {
  name: string;
  kind: string; // locality (town), neighbourhood, macrohood, region, country
  lon: number;
  lat: number;
}

/** Distance in meters between two points (haversine). */
export function distance(lon1: number, lat1: number, lon2: number, lat2: number): number {
  const rad = Math.PI / 180;
  const a =
    Math.sin(((lat2 - lat1) * rad) / 2) ** 2 +
    Math.cos(lat1 * rad) * Math.cos(lat2 * rad) * Math.sin(((lon2 - lon1) * rad) / 2) ** 2;
  return 2 * 6371000 * Math.asin(Math.sqrt(a));
}

// how far a label may be and still name the place: a neighbourhood nearby, or a town
const reach: Record<string, number> = { neighbourhood: 1500, macrohood: 3000, locality: 15000 };

/** The name to show for a position: the nearest neighbourhood or town label, if any is close. */
export function nearestPlace(labels: PlaceLabel[], lon: number, lat: number): string {
  let best = '';
  let bestScore = Infinity;
  for (const l of labels) {
    const max = reach[l.kind];
    if (!max || !l.name) continue;
    const d = distance(lon, lat, l.lon, l.lat);
    // a near neighbourhood beats a town, which is named only when nothing smaller is close
    const score = d / max;
    if (d <= max && score < bestScore) {
      best = l.name;
      bestScore = score;
    }
  }
  return best;
}

/** The place labels in the map tiles loaded now (the map shows where people are). */
export function labelsOnMap(map: Map): PlaceLabel[] {
  const labels: PlaceLabel[] = [];
  for (const source of ['area', 'world']) {
    if (!map.getSource(source)) continue;
    for (const f of map.querySourceFeatures(source, { sourceLayer: 'places' })) {
      if (f.geometry.type !== 'Point') continue;
      const [lon, lat] = f.geometry.coordinates;
      labels.push({
        name: String(f.properties.name ?? ''),
        kind: String(f.properties.kind ?? ''),
        lon,
        lat,
      });
    }
  }
  return labels;
}
