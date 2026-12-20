# Changelog

What changed in each release of Pusere. Installs update to the newest release; see
[docs/deploy.md](docs/deploy.md#updates-and-versions).

## v1.0.0 (2026-12-20)

The first release: version 1 of [the plan](docs/plan.md).

- Import: your Google Timeline history (the phone export from Android or iPhone, or Takeout's Records.json and monthly files, also zipped) or a Pusere export. See what's in the file first, import it in the background with progress, and undo it in one tap. Points you already have aren't added twice; Google's named visits show as stops in History.
- Export: any days as GPX, GeoJSON or CSV (also from a day in History), or everything in one zip (GeoJSON, CSV, GPX per year, places and a README), streamed straight from the database. Optionally, a zip of last month saved on the server each month.
- History: any day's route and stops of 10 minutes or more, with a time slider, distance and place names; name places (Home, Work) for the whole household; delete a day. Others' history stays private: ask for one day, which they share or not (and can take back later).
- Privacy: pause sharing for an hour, until tomorrow or until you turn it back on (others see "Paused", also in OwnTracks), optionally without recording; keep your history forever, 2 years, 1 year or 30 days; delete any days of your history. Only you can change these, not the owner.
- Ask: ask someone where they are; they get a notification with Share and Not now, and sharing sends one fresh location from the web app. An ask closes after 15 minutes, and there's one open ask at a time. Tapping a card on Now follows that person.
- Now: everyone on the map in their own colour, live as phones report, with cards for the place, how long ago, battery and accuracy; a location older than 3 hours is marked as possibly stopped. Tap a card to go to that person.
- The map: `deploy/get-map.sh` downloads your area (`PUSERE_MAP_BBOX`) and the world at low zoom, with fonts and icons, and Pusere serves them from `/maps`, in light and dark; phones load nothing from other map servers.
- Phones: add a phone and set up OwnTracks from a QR code or link; it reports its location to `/api/app/owntracks`, and each person sees the others on the OwnTracks map too.
- The Pusere name, icon (a map pin holding two people) and sky-blue brand colour.
- Started from [plasto](https://github.com/selfhostit/plasto) at `fcb7c58`, with its demo removed.
- The architecture and build plan, in `docs/plan.md`.
