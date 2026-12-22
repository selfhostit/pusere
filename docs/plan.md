# Pusere: architecture and build plan

Started 2026-12-16. This file is updated in the same PR as the change it describes.

## What Pusere is

Pusere is a private location app for two people (or a small household), built on [plasto](https://github.com/selfhostit/plasto) and running as one small container on your own server (a Raspberry Pi is enough). Each phone reports its location in the background, so both of you see where the other is right now and where you have been. When you want a fresh location, you tap **Ask**, and your partner chooses whether to share it with one tap.

It replaces Google Maps location sharing and Timeline, with [Dawarich](https://github.com/Freika/dawarich) as the model for the history features. It is not a copy: Pusere starts small, with a live map, history and Ask, and adds features later as separate modules.

**Principles**

- **Private by default.** The data lives in `pb_data` on your server and nowhere else. Phones only ever talk to Pusere: the map tiles, fonts and place names are served by Pusere too. There are no analytics, no Google services and no third-party map API.
- **Only on your tailnet.** It listens on `127.0.0.1` and is reached only through its Tailscale sidecar. It is never put on the internet, not even through a reverse proxy, and the repo ships no public-facing setup for it.
- **Both of you choose.** Each person shares from their own phone, can pause at any time and can delete their own history. Ask is a request that the other person answers, never a silent fetch.
- **Simple.** One Go binary on PocketBase, SQLite and one map file. No Postgres, Redis or extra services. A new library only when it saves real work.

## How it fits together

```mermaid
flowchart LR
  subgraph phone["Each phone"]
    ot["OwnTracks<br/>background tracking,<br/>queues points offline"]
    web["Pusere web app<br/>map, history, Ask"]
    tsp["Tailscale<br/>always-on VPN"]
  end
  subgraph server["Your server (e.g. a Raspberry Pi)"]
    side["Tailscale sidecar<br/>pusere.&lt;tailnet&gt;.ts.net"]
    app["Pusere: Go on PocketBase<br/>listens on 127.0.0.1 only"]
    data[("pb_data<br/>SQLite, map file,<br/>town names, backups")]
  end
  bak[("Your backup disk")]
  ot -- "location points (tailnet)" --> side
  web -- "app + Ask (tailnet)" --> side
  side --> app --> data
  app -. "push, via the browser's push service, encrypted" .-> web
  data -- "nightly backups, copied off" --> bak
```

OwnTracks posts points and the web app loads the map through the same Tailscale address; Pusere answers with live updates and push notifications. Apart from delivering push notifications, nothing else on the internet is involved, and the NAS only receives the nightly backup copy.

## Version 1 features

Version 1 has three screens: **Now**, **History** and **Settings**, plus the Ask flow.

**Now (live map)**

- Both people on one full-screen map, with the cards on a sheet under it, each as a dot in their own color with an accuracy circle. The map updates live through PocketBase realtime subscriptions, with no polling.
- A card per person: place name ("Home", or the nearest neighbourhood or town), "2 min ago", battery and charging, and accuracy.
- A stale warning when a phone hasn't made contact for 3 hours ("Last seen 14:20 near Lyon"), so a killed tracker is noticed.
- Tapping a card follows that person: the map stays on them as they move, until you move it yourself.

**History**

- Pick a person and a day (‹ › between days) and see the route as a line, with the stops where they stayed 10 minutes or more. Days are in your own time zone; a shared day is in the sharer's.
- A time slider scrubs through the day and shows where they were at that time.
- The track is simplified on the server before it is sent, so a busy day loads fast on a phone.
- Each person can delete their own points for a time range or a whole day.
- Export a range as GPX or GeoJSON.

**Ask location**

- An **Ask** button on the partner's card. They get a notification with **Share** and **Not now**.
- Share sends one fresh, precise fix taken from the web app while it is open. You get a notification back, and the map flies to it.
- An ask expires after 15 minutes. At most one open ask per pair, so it can't turn into nagging.

**Ask for a day**

- History is private: your partner never browses it. From their card or the History screen, they pick a day and tap **Ask for this day**. You get a notification (“Alex asks to see your 12 December”) with **Share** and **Not now**.
- Share opens that one calendar day to them, in your time zone: its route and stays, nothing before or after. Settings lists every day you’ve shared, and you can take any of them back.
- An ask for a day expires after 24 hours, and there’s one open ask per day, so it can’t turn into nagging.

**Settings (per person)**

- Sharing: on, or paused (for 1 hour, until tomorrow, or until turned back on).
- History: your partner sees your live location (unless paused), never your history. They can ask for a specific day, and you share that one day with a tap (see Ask for a day).
- Keep my history for: forever (the default), 2 years, 1 year or 30 days.
- Devices: add a phone, which shows its OwnTracks setup as a QR code, and remove it.
- Places: name the spots that matter (Home, Work), so the cards and history show names instead of coordinates.

**Import from Google Timeline**

- Each person imports their own history in Settings > Import: pick the file, see a preview ("2019-03-02 to 2026-12-10, 412,000 points, 3,180 visits"), then confirm.
- Accepts every Google format, detected from the file: the current phone export `Timeline.json` (Google Maps > Settings > Personal content > Export Timeline data, with `semanticSegments` and `rawSignals`), the iOS variant, and the older Takeout files: `Records.json` (raw points in E7 coordinates) and the monthly Semantic Location History files (`2022_APRIL.json`, which can be uploaded together as a zip).
- What is kept: raw points become `points` with source = google; Google's visits become `stays`, with the place name and address when the file has them; route paths become points along the way. Activity guesses (walking, in a car) are kept on the stay or point for later features.
- The file is read as a stream on the server in a background job, so a file of several hundred MB doesn't need that much memory, and the app stays usable. Progress shows on the screen, and a push notification arrives when the import is done.
- Importing twice doesn't double anything: a point at the same second for the same person is skipped. Each import can be undone in one tap, which deletes exactly the points and stays it added.
- The uploaded file is deleted from the server once it has been read.

**Export (no lock-in)**

- **Download all my data:** one zip with your points as GeoJSON (Pusere's own format, which Pusere and Dawarich can import), GPX per year (for any map or GIS tool), CSV (for a spreadsheet), the household's places, and a `README.txt` explaining the fields. It is streamed straight from the database while it downloads, so even years of history need no memory or waiting.
- **Export a range:** a day, a trip or a custom range from History, as GPX or GeoJSON.
- **Import a Pusere export:** the same Import screen takes a Pusere zip, so moving to a new install, or merging a backup back in, is the same one step.
- **Automatic monthly export** (optional, off by default): the first of each month at 04:00, a zip of the last month goes to `pb_data/exports/<user id>/`, where your own backup can pick it up. That gives plain files that any tool can read, even without Pusere.

## How Ask works

```mermaid
sequenceDiagram
  participant You
  participant P as Pusere on your server
  participant Partner as Your partner's phone
  You->>P: taps Ask on the partner's card
  P->>Partner: push: "Alex asks where you are" (Share / Not now)
  Partner->>Partner: taps Share, web app takes a fresh GPS fix
  Partner->>P: answer: lat, lon, accuracy
  P->>P: stores the point, updates the live position
  P->>You: push + live map update
  Note over You,Partner: Not now, or no answer in 15 minutes: the ask closes as declined or expired,<br/>you get one quiet notification, and no location is taken.
```

A service worker can't read the location, so tapping Share opens the web app, which takes one fix while it is on screen and sends it. OwnTracks is never told to report on an ask: the only location an ask produces is the one your partner chose to send.

## Phones

Each phone runs two apps beside the Pusere web app: **OwnTracks** for background tracking and **Tailscale** to reach your server. A web app can't do the tracking: Android browsers stop giving web pages the location once the app leaves the screen.

**OwnTracks (the tracker)**

- Open source and battery-tuned. The OSS build from F-Droid or GitHub needs no Google Play services.
- Mode **HTTP**, URL `https://pusere.<tailnet>.ts.net/api/app/owntracks`. The username is the phone's id and the password is a **device token**, both made by Pusere (no email address goes on the phone), never the account password, because OwnTracks keeps it on the phone. The Phones card walks through the setup, shows all of this as a QR code or link that OwnTracks imports, and says when the first location arrives. Since OwnTracks 2.6 importing needs **Allow external configuration** (Preferences > Remote Control), which is off by default and can't be switched on by the setup itself.
- Monitoring mode **Significant** for everyday use (a fix every few hundred meters, light on battery), or **Move** for a detailed track while traveling. Pusere can switch it with a remote command later.
- Battery optimisation off for OwnTracks. It keeps a permanent notification while it runs, so it can't track without the person knowing.
- When the server or the tailnet can't be reached, OwnTracks [queues the points and sends them later](https://owntracks.org/booklet/tech/http/), so history has no gaps after a tunnel or a flight.

**Tailscale**

- Always-on VPN set in Android's settings, so OwnTracks can reach your server from anywhere. Tailscale only routes tailnet addresses; all other traffic goes out as usual.
- The phones need nothing open to the internet, and nobody outside the tailnet can send points or read them.

**The Pusere web app**

- Installed to the home screen from `https://pusere.<tailnet>.ts.net`, with notifications turned on. It is used for looking at the map and for answering an Ask.

**Bonus from OwnTracks:** Pusere's reply to each OwnTracks post can include the partner's latest location, so the partner also appears on the OwnTracks map. That needs no extra work on the phone.

## Privacy model

Each person controls their own location: the server enforces it in PocketBase API rules, not only in the web app.

| Who | Can see | Enforced by |
| --- | --- | --- |
| You | All your own points, places and asks | API rule `user = @request.auth.id` |
| Your partner | Your latest position, unless you have paused | `positions` rule checks `paused_until` |
| Your partner | Only the days you chose to share after they asked, never the rest of your history | `points` stay readable only by their owner; history is read through `/api/app/track`, which checks `access.SeesDay` for a shared `day_shares` record for that day |
| OwnTracks on a phone | Writes that phone's points; reads only the partner's latest position | Device token, checked in the `/owntracks` route |
| The owner in the admin UI (`/_/`) | Everything in the database | PocketBase superuser; the honest limit of any self-hosted app |
| Anyone outside the tailnet | Nothing | Listens on `127.0.0.1`; Tailscale sidecar only |

- **Pause** stops your position being shown at once. Points from the phone are still kept in your own history unless you also choose "Pause recording", which makes the server drop them. A pause shows your partner "Paused", never the last place before it.
- **Retention** is a nightly job that deletes your points older than your chosen period. Deleting is real: the row is gone at once, but it stays in older backups until they rotate out (7 nightly backups, plus any copies your own backup keeps).
- **Device tokens** are random, stored only as a hash, and can be removed from the Devices screen if a phone is lost. They can't sign in to the web app.
- **Nothing leaves your server.** Tiles, fonts, map sprites and place names are served by Pusere. The page's Content Security Policy (from plasto) blocks requests to other hosts, so a library can't call home by accident.
- **Push notifications** go through the phone browser's push service (Google's for Chrome on Android), as in every plasto app. The payload is encrypted end to end, and Pusere keeps it short: "Alex asks where you are", with no coordinates in any notification.
- **Backups** are the database and the map file in `pb_data`, which you copy to another disk or machine you trust. Those copies hold your whole location history, so keep them private.

## Data model

The collections on top of plasto's `users`, all defined in Go migrations. One install is one household: everyone signed in is a partner of everyone else.

| Collection | Fields | Notes |
| --- | --- | --- |
| `users` (plasto, extended) | paused\_until, pause\_recording, keep\_days (0 = forever, the default) | plasto's role, name and push stay as they are. Only the person can change these three, not the owner. Colours come from the order people joined |
| `devices` | user, name, token\_hash, last\_seen, battery, charging, app\_version | One per phone. The token is shown once, when the device is added |
| `points` | user, device, at, lat, lon, accuracy, altitude, speed, course, battery, charging, connection, trigger, source | Index on (user, at). `source = owntracks, ask, web, google or pusere (an imported export); import links imported points to their import, for undo.` `trigger` keeps OwnTracks' reason (ping, manual, reportLocation) |
| `positions` | user, point, at, reported, lat, lon, accuracy, battery, charging | One row per person, kept on their newest point by `backend/points`. `reported` is when the phone last made contact: a phone that lies still repeats its last location with that location's time, so the stale warning goes by the later of `at` and `reported`. The live map subscribes to this small collection, never to `points` |
| `asks` | from, to, status, expires, answered\_at, point | status = open, shared, declined or expired |
| `places` | name, lat, lon, radius, icon, by | Shared by the household. Used for names on cards and in history, later for arrive and leave alerts |
| `stays` | user, name, address, lat, lon, from, to, import | Only the visits an import brings (Google's named visits). Stops in History are found from the day's points when it's read: anywhere someone stayed 10 minutes or more within 100 m (`geo.Stays`) |

**Size:** OwnTracks in Significant mode sends roughly 200 to 1,000 points a day per phone. That is under a million rows a year for two people, about 100 to 200 MB of SQLite, so no special storage is needed. A setting caps history per person anyway.

**Place names** come from your own `places` first, then the nearest neighbourhood or town label in the map tiles Pusere already serves (OpenStreetMap data), so there is no online geocoder and nothing extra to download. Statistics that need names on the server (version 2) add a bundled [GeoNames](https://www.geonames.org/) list then. Street addresses wait for version 2 (see there).

**Imports** add one collection, `imports`: user, file\_name, size, format (google-phone, google-ios, google-records, google-semantic, pusere), status (reading, preview, running, done, failed, undone), progress, points, visits, first, last, added\_points, added\_visits, error. The upload sits in `pb_data/imports/<id>` until it has been read. Points and stays it adds link to it, for undo; the (user, at) check on `points` makes repeated imports safe.

**Ask for a day** adds `day_shares`: owner, viewer, day (a calendar date), status (open, shared, declined, expired, revoked), answered\_at. Only a `shared` row lets the viewer read the owner’s points and stays for that day.

## API routes

Most reads and writes use PocketBase's own collection API with the rules above. Custom routes live under `/api/app/`, as plasto's conventions say.

| Route | Who | What it does |
| --- | --- | --- |
| `POST /api/app/owntracks` | OwnTracks, Basic auth with a device token | Takes OwnTracks JSON (`_type: location`; ignores the rest and empty bodies). Stores a point, updates `positions`, and replies with the partner's latest `location` and `card` |
| `POST /api/app/asks` | Signed-in person | Opens an ask to the partner, or returns the one already open. Sends the push |
| `POST /api/app/asks/{id}/answer` | The person asked | `{share: true, lat, lon, accuracy}` or `{share: false}`. Stores the point with source = ask and notifies the asker |
| `GET /api/app/track?user=&from=&to=` | Signed-in person, if allowed to see that history | The route as GeoJSON, simplified for the zoom level, plus stays in that range |
| `GET /api/app/export?format=gpx\|geojson\|csv&from=&to=&tz=` and `GET /api/app/export.zip` | Signed-in person, own history (or a short-lived file token in `?token=`, so the browser downloads it directly) | Downloads a range, or everything |
| `POST /api/app/devices` | Signed-in person | Adds a device and returns its token and the OwnTracks setup once (the QR code) |
| `GET /maps/*` | Anyone who can load the web app | The PMTiles map file with HTTP Range requests, plus its fonts and sprites |

Imports add four routes for the signed-in person's own data: `POST /api/app/imports` (upload a file; the preview follows in the background), `POST /api/app/imports/{id}/confirm`, `/cancel` (before anything was saved) and `/undo` (after).

Ask for a day adds `POST /api/app/day-shares` (ask for a day), `POST /api/app/day-shares/{id}/answer` (share or not now) and `POST /api/app/day-shares/{id}/revoke`.

Rate limits come from plasto. The `owntracks` route allows a burst big enough for a phone that empties its queue after a day offline.

## Libraries

Use plasto as the base: it already provides sign-in, roles, realtime, Web Push, scheduled jobs, nightly backups, the Tailscale sidecar and the locked-down container. On top of it, Pusere adds three libraries and the map data; the little geometry it needs (distances, simplifying a track, finding stays) is its own `backend/geo`.

| Library or data | For | License |
| --- | --- | --- |
| [plasto](https://github.com/selfhostit/plasto) (PocketBase, Svelte 5, Tailwind 4) | The whole app skeleton | MIT |
| [OwnTracks](https://owntracks.org/) for Android | Background tracking on the phones | EPL-2.0 |
| [MapLibre GL JS](https://maplibre.org/) | Drawing the map, dots, routes and heatmaps in the web app | BSD-3-Clause |
| [pmtiles](https://docs.protomaps.com/pmtiles/maplibre) (JS) | Lets MapLibre read map tiles straight from one file on your server, using Range requests | BSD-3-Clause |
| [@protomaps/basemaps](https://github.com/protomaps/basemaps) + basemaps-assets | Map style in light and dark, with fonts and icons bundled in the image | BSD-3-Clause (style), OFL (fonts) |
| [qrcode](https://www.npmjs.com/package/qrcode) (JS) | The OwnTracks setup QR code on the Devices screen | MIT |
| [Protomaps](https://protomaps.com/) basemap extract | The map itself: the area you choose in full detail (a bounding box in .env), the world at low zoom, in one `.pmtiles` file | ODbL (OpenStreetMap), credited on the map |
| [GeoNames](https://www.geonames.org/) cities1000 (version 2) | Town names for statistics, offline | CC BY 4.0, credited in the app |

**Map file:** `pmtiles extract` cuts a region from Protomaps' free daily planet build. A country-sized extract is roughly 100 MB to a few hundred MB, so run it with `--dry-run` first to see the size. A low-zoom world layer (zoom 0 to 6) adds about 50 MB, so a trip abroad still shows a coarse map. `deploy/get-map.sh` downloads the file once into `pb_data/maps/`, and a yearly re-run refreshes it. It is left out of backups because it can be downloaded again.

**Left out on purpose:** Leaflet (MapLibre handles vector tiles and smooth zoom better), an online geocoder such as Nominatim or Photon (sends coordinates out, or is too heavy for a Raspberry Pi in version 1), MQTT (needs a broker; HTTP mode is enough) and any map API that needs a key.

## Hosting

Pusere runs anywhere Docker runs and stays on; a Raspberry Pi 4 or 5 is enough. A machine that sleeps at night leaves a gap in the live position, though OwnTracks sends the queued points when it wakes.

- **Install:** the selfhostit installer, or `deploy/docker-compose.yml` with `deploy/docker-compose.tailscale.yml`. The app listens on `127.0.0.1` only, and its Tailscale sidecar serves `https://pusere.<tailnet>.ts.net` with a real certificate, which push notifications and installing the app both need.
- **Tailnet only:** unlike other selfhostit apps, Pusere ships no Funnel or public reverse proxy file.
- **Map:** `deploy/get-map.sh` downloads the world at low zoom plus one area in full detail, set by `PUSERE_MAP_BBOX` in `.env` (west,south,east,north). A town and its surroundings is a few tens of MB.
- **Memory:** about 30 MB when idle; `mem_limit: 512m` leaves room for imports.
- **Backups:** Pusere writes nightly backups to `pb_data/backups/` (7 kept). Copy them off the machine, leaving out the live `*.db` files and `pb_data/maps/` (downloaded again).
- **Health:** `/api/health` for your own monitoring; the Now screen marks a phone that hasn't reported for 3 hours.
- **Updates:** images for amd64, arm64 and arm/v7 on `ghcr.io/selfhostit/pusere`; installs follow the major version.

Nothing about any one install (place names, addresses, tailnet names, people) goes in this repo: examples use made-up names.

## Adding features later

Every feature is a small module with the same four parts, so adding one never means touching the others.

1. **Backend:** `backend/app/<feature>.go` with a `register<Feature>(app)` called from `app.Register`, holding its routes, hooks and jobs.
2. **Schema:** its own migration in `backend/migrations/`, adding collections or fields, never editing another feature's.
3. **Web app:** a folder `web/src/features/<feature>/` with its screen and a map layer if it draws on the map. The lists in `web/src/features/index.ts` say where it shows up: as a screen, a section in Settings, an action on someone's card, or a question above every screen. `web/src/components/Shell.svelte` puts them together.
4. **Feature list:** one line in `backend/app/features.go` and one in `web/src/features/index.ts` turn it on. There are no runtime switches until someone needs one.

## Engineering principles

Pusere follows DRY, YAGNI and KISS, with each rule tied to a concrete place in the code, so a review can check it.

**DRY: one place for each thing**

| Shared piece | What it owns | Used by |
| --- | --- | --- |
| `backend/points` | The only code that writes points: insert with the (user, at) duplicate check, then update `positions` | OwnTracks route, Ask, web fixes, every import |
| `backend/geo` | Pure functions: distance, track simplifying, stay detection, nearest town | History, stays, stats, visits, trips, alerts |
| `backend/formats` | One reader or writer per format behind two small interfaces (`Reader` gives points and stays, `Writer` takes them) | Import, export, the OwnTracks route |
| `backend/access` | `CanSee(viewer, owner, what)`, the one rule for live, history and paused | Every custom route; the collection API rules mirror it, and one table-driven test checks both |
| `web/src/lib/map` | One MapLibre map (style, tiles, light and dark) with `addLayer` for features | Now, History, trips, heatmap, photos |

**YAGNI: build what a step needs, nothing earlier**

- No code for a feature before its step: version 2 modules stay in this plan until they're started.
- No plugin system: features are a static list in Go and in the web app. No multi-household support: one install is one household.
- No settings that nobody asked for. Each new option needs a person who wants it.

**KISS: the simplest thing that works on a Pi**

- SQLite through PocketBase, no ORM and no extra service. A new dependency needs a clear need, which CLAUDE.md asks for too.
- Plain Go and Svelte: no state library and no component kit beyond what plasto ships.
- Background work uses plasto's `jobs`, not queues. A Python worker only for what Go can't do well (Immich photo matching, perhaps).

**Easy to maintain**

- A feature is removable: delete its folder and its line in the feature list, and a down migration drops its collections.
- Each module has its own tests next to it; `make check test` must pass before every commit, and CI runs them on every PR.
- Dependabot and the security scans come from plasto. Upstream plasto fixes are copied in by hand, in their own PR, since Pusere isn't linked to the template after it's made.
- The plan (this doc, also `docs/plan.md` in the repo) is updated in the same PR as the change it describes.

## Build plan

Each step is one PR that leaves the app working, the way Shoppa was built. Steps 1 to 6 already give a usable live map with Ask; the rest of version 1 builds on it.

1. **Skeleton:** create `selfhostit/pusere` from the plasto template, run `rename.sh` and `strip-demo.sh`, add this plan as `docs/plan.md`, and the deploy files.
2. **Brand:** name, icon and brand colour.
3. **Devices and OwnTracks:** `devices` with hashed tokens, the `/api/app/owntracks` route, `points` and `positions`, the QR setup, and a test that replays recorded OwnTracks payloads.
4. **The map:** MapLibre with the PMTiles file and the Protomaps style served by Pusere, `get-map.sh`, light and dark, and the OpenStreetMap credit.
5. **Now screen:** both people live in their own colours, the cards, place names from the map's own labels (no lookup leaves the server), and the stale warning.
6. **Ask:** `asks`, the push with Share and Not now, the answer page, expiry.
7. **Privacy controls:** pause, pause recording, share history, keep-for, delete a range, and API rule tests for every row of the privacy table.
8. **History:** the day view, simplified tracks, the time slider, stays (found when a day is read), places, and Ask for a day.
9. **Export:** a range as GPX and GeoJSON, then the all-data zip and the optional monthly export.
10. **Google import:** the three formats as streaming readers with sample files in the tests, the preview, background import, skipping duplicates, undo, and importing a Pusere zip.
11. **Hosting polish:** deploy docs, the map download, health check and backup notes.
12. **README** with phone screenshots, and an entry in the selfhostit docs and installer if Pusere becomes one of the public apps.

## Version 2 ideas

All nine are agreed for version 2, each as one module from "Adding features later", built one PR at a time after version 1 is released. The first five are taken from [Dawarich](https://github.com/Freika/dawarich)'s features; the last four use what already runs on the home server.

| Feature | What it does | Builds on |
| --- | --- | --- |
| Arrive and leave alerts | "Anna arrived at Work", per place and per person, opt-in by the person being tracked | OwnTracks regions sent with the `setWaypoints` command; the phone detects them itself, so it costs almost no battery |
| Visits | Suggested visits you confirm or reject, and a list of places with their visit counts | `stays` |
| Trips | A named range with its route, distance, time, notes and photos | History, plus Immich below |
| Statistics | Distance per month, countries and cities visited, days in each country, time at home | `points`, GeoNames |
| Map layers | Heatmap, "places I've been" (fog of war), all routes for a year | MapLibre layers |
| Immich photos on the map | Photos from a self-hosted Immich shown on the day and trip where they were taken, and Immich's photo locations used to fill gaps in history | Immich API key, a worker |
| Home Assistant | Each person as a `device_tracker` in Home Assistant, for presence automations (lights off when you both leave) | A small route Home Assistant polls, or an MQTT bridge |
| Street addresses | "Main Street 10" instead of "near Lyon", looked up offline | A geocoder for your own region (Photon or a small Nominatim), only if the server has the memory to spare |
| More people | Family and friends with their own visibility per person | `shares` between people instead of "everyone sees everyone" |

## Progress and decisions

**Now:** version 1 is done (steps 1 to 12), released as 0.1.0, and has its three screens with tabs since 0.2.0. **Next:** version 2 modules, one PR each. **Blocked:** nothing.

- [x] Name chosen: Pusere
- [x] Base chosen: plasto, hosted on your own server with a Tailscale sidecar
- [x] Background tracking by OwnTracks in HTTP mode, no own Android app in version 1
- [x] History is kept forever by default; each person can choose a shorter period
- [x] History is private; the partner can ask for specific days, shared one day at a time
- [x] Map: each install picks its own area in `.env`, in full detail, plus the world at low zoom
- [x] Public selfhostit app for any two people, like splitwiz, with nothing about any one install in the repo

**Risks**

- **Android kills the tracker.** Some phones, Samsung and Xiaomi especially, stop background apps despite the settings. Mitigation: the stale alert, plus the setup steps on [dontkillmyapp.com](https://dontkillmyapp.com/) for each phone model.
- **Tailscale turned off on a phone.** Points wait in OwnTracks' queue and arrive later, so history survives, but live position is stale until it reconnects.
- **Google's export formats change.** Google moved Timeline to the phone in 2024 and changed the export since. Each format has its own reader with sample files in the tests, and the preview shows what was found before anything is written.
- **A big import on a small server.** Streaming keeps memory flat; the job runs in the background with progress, and can be undone.

**Sources:** [OwnTracks HTTP mode](https://owntracks.org/booklet/tech/http/) · [OwnTracks on Android](https://owntracks.org/booklet/features/android/) · [Dawarich](https://github.com/Freika/dawarich) · [Google Timeline export formats (Dawarich blog)](https://dawarich.app/blog/whats-inside-your-google-timeline-export/) · [Protomaps getting started](https://docs.protomaps.com/guide/getting-started) · [PMTiles for MapLibre](https://docs.protomaps.com/pmtiles/maplibre) · [plasto](https://github.com/selfhostit/plasto)
