# Changelog

What changed in each release of Pusere. Installs update to the newest release; see
[docs/deploy.md](docs/deploy.md#updates-and-versions).

## Unreleased

- The map: `deploy/get-map.sh` downloads your area (`PUSERE_MAP_BBOX`) and the world at low zoom, with fonts and icons, and Pusere serves them from `/maps`, in light and dark; phones load nothing from other map servers.
- Phones: add a phone and set up OwnTracks from a QR code or link; it reports its location to `/api/app/owntracks`, and each person sees the others on the OwnTracks map too.
- The Pusere name, icon (a map pin holding two people) and sky-blue brand colour.
- Started from [plasto](https://github.com/selfhostit/plasto) at `fcb7c58`, with its demo removed.
- The architecture and build plan, in `docs/plan.md`.
