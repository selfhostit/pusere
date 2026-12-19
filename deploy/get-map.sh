#!/bin/sh
# Downloads the map Pusere shows into ./pb_data/maps, so phones never load map
# tiles from anyone else:
#   area.pmtiles   your area in full detail (PUSERE_MAP_BBOX in .env)
#   world.pmtiles  the whole world at low zoom, for trips
#   fonts/, sprites/  the labels' fonts and the map's icons
# The tiles come from Protomaps' daily OpenStreetMap build. Run it from the folder
# with docker-compose.yml and .env; run it again to update the map.
# Needs Docker and curl. The pmtiles image runs on amd64 and arm64.
set -eu

# Protomaps' tools and assets, pinned
PMTILES_IMAGE=protomaps/go-pmtiles:v1.30.1
ASSETS=https://raw.githubusercontent.com/protomaps/basemaps-assets/028c18f713baecad011301ff7a69acc39bcc2ae7

if [ -z "${PUSERE_MAP_BBOX:-}" ] && [ -f .env ]; then
	PUSERE_MAP_BBOX=$(sed -n 's/^PUSERE_MAP_BBOX=//p' .env | tail -n 1)
fi
if [ -z "${PUSERE_MAP_WORLD_ZOOM:-}" ] && [ -f .env ]; then
	PUSERE_MAP_WORLD_ZOOM=$(sed -n 's/^PUSERE_MAP_WORLD_ZOOM=//p' .env | tail -n 1)
fi
bbox=${PUSERE_MAP_BBOX:-}
world_zoom=${PUSERE_MAP_WORLD_ZOOM:-5}
number='-\{0,1\}[0-9]\{1,3\}\(\.[0-9]*\)\{0,1\}'
if ! printf '%s' "$bbox" | grep -q "^$number,$number,$number,$number\$"; then
	echo "Set PUSERE_MAP_BBOX in .env to your area as west,south,east,north," >&2
	echo "for example PUSERE_MAP_BBOX=4.74,51.83,5.55,52.26 (find yours at https://bboxfinder.com)." >&2
	exit 1
fi

maps=pb_data/maps
mkdir -p "$maps/fonts" "$maps/sprites"

# the newest daily build; the bucket keeps the last week
build=
for days_ago in 1 2 3 4 5 6; do
	day=$(date -u -d "@$(($(date +%s) - days_ago * 86400))" +%Y%m%d 2>/dev/null ||
		date -u -v-"${days_ago}"d +%Y%m%d)
	if curl -fsI "https://build.protomaps.com/$day.pmtiles" >/dev/null; then
		build=https://build.protomaps.com/$day.pmtiles
		break
	fi
done
[ -n "$build" ] || { echo "No Protomaps build found from the last week." >&2; exit 1; }
echo "Map data: $build"

pmtiles() {
	docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/$maps:/maps" "$PMTILES_IMAGE" "$@"
}
# write to a temporary name, so the app keeps the old map until the new one is whole
echo "Your area ($bbox)..."
pmtiles extract "$build" /maps/area.pmtiles.new --bbox="$bbox"
mv "$maps/area.pmtiles.new" "$maps/area.pmtiles"
echo "The world up to zoom $world_zoom..."
pmtiles extract "$build" /maps/world.pmtiles.new --maxzoom="$world_zoom"
mv "$maps/world.pmtiles.new" "$maps/world.pmtiles"

echo "Fonts and icons..."
for flavor in light dark; do
	for file in "$flavor.json" "$flavor.png" "$flavor@2x.json" "$flavor@2x.png"; do
		curl -fsSL --retry 3 -o "$maps/sprites/$file" "$ASSETS/sprites/v4/$file"
	done
done
for font in "Noto Sans Regular" "Noto Sans Medium" "Noto Sans Italic"; do
	mkdir -p "$maps/fonts/$font"
	start=0
	while [ $start -lt 65536 ]; do
		echo "$start-$((start + 255))"
		start=$((start + 256))
	done | xargs -P 8 -I '{}' curl -fsSL --retry 3 \
		-o "$maps/fonts/$font/{}.pbf" "$ASSETS/fonts/$(echo "$font" | sed 's/ /%20/g')/{}.pbf"
done

du -sh "$maps" | sed 's/\t.*/ in pb_data\/maps. Reload Pusere to see the map./'
