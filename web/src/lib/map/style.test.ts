import { describe, expect, it } from 'vitest';
import { mapLanguage, mapStyle } from './style';

const origin = 'https://pusere.example.ts.net';

describe('mapStyle', () => {
  it('loads everything from Pusere itself', () => {
    const style = mapStyle(origin, { world: true, area: true }, false, 'en');
    const urls = [
      style.glyphs,
      style.sprite,
      ...Object.values(style.sources).map((s) => ('url' in s ? s.url : '')),
    ];
    for (const url of urls) {
      expect(String(url).replace('pmtiles://', '').startsWith(`${origin}/maps/`)).toBe(true);
    }
  });

  it('draws the area on top of the world, with one background', () => {
    const style = mapStyle(origin, { world: true, area: true }, false, 'en');
    const ids = style.layers.map((l) => l.id);
    expect(ids.filter((id) => id.endsWith('background'))).toEqual(['world-background']);
    const lastWorld = ids.map((id) => id.startsWith('world-')).lastIndexOf(true);
    expect(ids.findIndex((id) => id.startsWith('area-'))).toBeGreaterThan(lastWorld);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it('uses only the files the server has', () => {
    const style = mapStyle(origin, { world: false, area: true }, true, 'en');
    expect(Object.keys(style.sources)).toEqual(['area']);
    expect(style.layers.some((l) => l.id === 'area-background')).toBe(true);
    expect(style.sprite).toBe(`${origin}/maps/sprites/dark`);
  });
});

describe('mapLanguage', () => {
  it('uses the browser language when the map has it', () => {
    expect(mapLanguage('nl-BE')).toBe('nl');
    expect(mapLanguage('fr')).toBe('fr');
  });

  it('falls back to English', () => {
    expect(mapLanguage('xx-YY')).toBe('en');
  });
});
