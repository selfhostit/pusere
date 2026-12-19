import { language_script_pairs, layers, namedFlavor } from '@protomaps/basemaps';
import type {
  LayerSpecification,
  StyleSpecification,
  VectorSourceSpecification,
} from 'maplibre-gl';

/** The map files deploy/get-map.sh downloads, and which of them this server has. */
export interface MapFiles {
  world: boolean;
  area: boolean;
}

export const ATTRIBUTION =
  '<a href="https://www.openstreetmap.org/copyright">© OpenStreetMap</a> · <a href="https://protomaps.com">Protomaps</a>';

/** The label language: the browser's if the basemap has it, else English. */
export function mapLanguage(browser: string): string {
  const lang = browser.toLowerCase().split('-')[0];
  return language_script_pairs.some((p) => p.lang === lang) ? lang : 'en';
}

/**
 * The map style: the world at low zoom under one area in full detail, with tiles,
 * fonts and icons all served by Pusere (`origin`), never by anyone else.
 */
export function mapStyle(
  origin: string,
  files: MapFiles,
  dark: boolean,
  lang: string,
): StyleSpecification {
  const flavor = namedFlavor(dark ? 'dark' : 'light');
  const sources: Record<string, VectorSourceSpecification> = {};
  let all: LayerSpecification[] = [];
  for (const name of ['world', 'area'] as const) {
    if (!files[name]) continue;
    sources[name] = {
      type: 'vector',
      url: `pmtiles://${origin}/maps/${name}.pmtiles`,
      attribution: ATTRIBUTION,
    };
    const own = layers(name, flavor, { lang })
      // one background is enough: the area draws on top of the world
      .filter((l) => !(name === 'area' && files.world && l.type === 'background'))
      .map((l) => ({ ...l, id: `${name}-${l.id}` }) as LayerSpecification);
    all = all.concat(own);
  }
  return {
    version: 8,
    glyphs: `${origin}/maps/fonts/{fontstack}/{range}.pbf`,
    sprite: `${origin}/maps/sprites/${dark ? 'dark' : 'light'}`,
    sources,
    layers: all,
  };
}
