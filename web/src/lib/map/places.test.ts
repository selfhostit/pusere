import { describe, expect, it } from 'vitest';
import { distance, nearestPlace, type PlaceLabel } from './places';

// a made-up town with two neighbourhoods, around 0,0
const labels: PlaceLabel[] = [
  { name: 'Townsville', kind: 'locality', lon: 0, lat: 0 },
  { name: 'North End', kind: 'neighbourhood', lon: 0, lat: 0.01 },
  { name: 'Riverside', kind: 'neighbourhood', lon: 0.02, lat: 0 },
  { name: 'Some Region', kind: 'region', lon: 0, lat: 0.001 },
];

describe('distance', () => {
  it('is about 111 km per degree at the equator', () => {
    expect(distance(0, 0, 1, 0)).toBeCloseTo(111195, -2);
  });
});

describe('nearestPlace', () => {
  it('names the neighbourhood when it is close', () => {
    expect(nearestPlace(labels, 0, 0.0095)).toBe('North End');
  });

  it('names the town when no neighbourhood is close', () => {
    expect(nearestPlace(labels, -0.03, 0)).toBe('Townsville');
  });

  it('never uses regions or countries, and says nothing far from any town', () => {
    expect(nearestPlace(labels, 1, 1)).toBe('');
    expect(nearestPlace([labels[3]], 0, 0)).toBe('');
  });
});
