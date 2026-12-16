# Pusere: architecture and build plan

Started 2026-12-16. This file is updated in the same PR as the change it describes.

## What Pusere is

Pusere is a private location app for two people (or a small household), built on [plasto](https://github.com/selfhostit/plasto) and running as one container on the Pi. Each phone reports its location in the background, so both of you see where the other is right now and where you have been. When you want a fresh location, you tap **Ask**, and your partner chooses whether to share it with one tap.

It replaces Google Maps location sharing and Timeline, with [Dawarich](https://github.com/Freika/dawarich) as the model for the history features. It is not a copy: Pusere starts small, with a live map, history and Ask, and adds features later as separate modules.

**Principles**

- **Private by default.** The data lives in `pb_data` on the Pi and nowhere else. Phones only ever talk to Pusere: the map tiles, fonts and place names are hosted on the Pi too. There are no analytics, no Google services and no third-party map API.
- **Only on your tailnet.** It listens on `127.0.0.1` and is reached only through its Tailscale sidecar. It is never put on the internet, not even through the NAS reverse proxy, the same rule plasto sets for cameras.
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
  subgraph pi["Raspberry Pi"]
    side["Tailscale sidecar<br/>pusere.&lt;tailnet&gt;.ts.net"]
    app["Pusere: Go on PocketBase<br/>127.0.0.1:8097"]
    data[("pb_data<br/>SQLite, map file,<br/>town names, backups")]
  end
  nas[("Synology NAS")]
  ot -- "location points (tailnet)" --> side
  web -- "app + Ask (tailnet)" --> side
  side --> app --> data
  app -. "push, via the browser's push service, encrypted" .-> web
  data -- "nightly copy, 07:30" --> nas
```

OwnTracks posts points and the web app loads the map through the same Tailscale address; Pusere answers with live updates and push notifications. Apart from delivering push notifications, nothing else on the internet is involved, and the NAS only receives the nightly backup copy.

## Version 1 features

Version 1 has three screens: **Now**, **History** and **Settings**, plus the Ask flow.

**Now (live map)**

- Both people on one map, each as a dot in their own color with an accuracy circle. The map updates live through PocketBase realtime subscriptions, with no polling.
- A card per person: place name ("Home", or the nearest town), "2 min ago", battery and charging, and moving or still.
- A stale warning when a phone hasn't reported for 3 hours ("Last seen 14:20 near Leuven"), so a killed tracker is noticed.
- "Follow" keeps the map centered on one person. The map's area is limited to the downloaded region (see Libraries).

**History**

- Pick a person and a day (swipe between days) and see the route as a line, with the stops where they stayed 10 minutes or more.
- A time slider scrubs through the day and shows where they were at that time.
- The track is simplified on the server before it is sent, so a busy day loads fast on a phone.
- Each person can delete their own points for a time range or a whole day.
- Export a range as GPX or GeoJSON.

**Ask location**

- An **Ask** button on the partner's card. They get a notification with **Share** and **Not now**.
- Share sends one fresh, precise fix taken from the web app while it is open. You get a notification back, and the map flies to it.
- An ask expires after 15 minutes. At most one open ask per pair, so it can't turn into nagging.

**Settings (per person)**

- Sharing: on, or paused (for 1 hour, until tomorrow, or until turned back on).
- Partner can see my history: on or off. Your live location is shared either way unless paused.
- Keep my history for: 30 days, 1 year, 2 years or forever (the default is up for agreement, see Decisions).
- Devices: add a phone, which shows its OwnTracks setup as a QR code, and remove it.
- Places: name the spots that matter (Home, Work), so the cards and history show names instead of coordinates.

**Import from Google Timeline**

- Each person imports their own history in Settings > Import: pick the file, see a preview ("2019-03-02 to 2026-12-10, 412,000 points, 3,180 visits"), then confirm.
- Accepts every Google format, detected from the file: the current phone export `Timeline.json` (Google Maps > Settings > Personal content > Export Timeline data, with `semanticSegments` and `rawSignals`), the iOS variant, and the older Takeout files: `Records.json` (raw points in E7 coordinates) and the monthly Semantic Location History files (`2022_APRIL.json`, which can be uploaded together as a zip).
- What is kept: raw points become `points` with source = google; Google's visits become `stays`, with the place name and address when the file has them; route paths become points along the way. Activity guesses (walking, in a car) are kept on the stay or point for later features.
- The file is read as a stream on the Pi in a background job, so a file of several hundred MB doesn't need that much memory, and the app stays usable. Progress shows on the screen, and a push notification arrives when the import is done.
- Importing twice doesn't double anything: a point at the same second for the same person is skipped. Each import can be undone in one tap, which deletes exactly the points and stays it added.
- The uploaded file is deleted from the Pi once it has been read.

**Export (no lock-in)**

- **Download all my data:** one zip with your points as GeoJSON (Pusere's own format, which Pusere and Dawarich can import), GPX per year (for any map or GIS tool), CSV (for a spreadsheet), your places and stays, and a `README.txt` explaining the fields. A large export is built in the background and announced by push.
- **Export a range:** a day, a trip or a custom range from History, as GPX or GeoJSON.
- **Import a Pusere export:** the same Import screen takes a Pusere zip, so moving to a new install, or merging a backup back in, is the same one step.
- **Automatic monthly export** (optional, off by default): the first of each month, a zip of the last month goes to `pb_data/exports/`, which the existing NAS backup picks up. That gives plain files on the NAS that any tool can read, even without Pusere.

## How Ask works

```mermaid
sequenceDiagram
  participant You
  participant P as Pusere on the Pi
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

Each phone runs two apps beside the Pusere web app: **OwnTracks** for background tracking and **Tailscale** to reach the Pi. A web app can't do the tracking: Android browsers stop giving web pages the location once the app leaves the screen.

**OwnTracks (the tracker)**

- Open source and battery-tuned. The OSS build from F-Droid or GitHub needs no Google Play services.
- Mode **HTTP**, URL `https://pusere.<tailnet>.ts.net/api/app/owntracks`. The username is the person's Pusere login name and the password is a **device token** that Pusere generates, never the account password, because OwnTracks keeps it on the phone. The Devices screen shows all of this as a QR code that OwnTracks imports.
- Monitoring mode **Significant** for everyday use (a fix every few hundred meters, light on battery), or **Move** for a detailed track while traveling. Pusere can switch it with a remote command later.
- Battery optimisation off for OwnTracks. It keeps a permanent notification while it runs, so it can't track without the person knowing.
- When the Pi or the tailnet can't be reached, OwnTracks [queues the points and sends them later](https://owntracks.org/booklet/tech/http/), so history has no gaps after a tunnel or a flight.

**Tailscale**

- Always-on VPN set in Android's settings, so OwnTracks can reach the Pi from anywhere. Tailscale only routes tailnet addresses; all other traffic goes out as usual.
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
| Your partner | Your history, only if you turned on "Partner can see my history" | `points` rule checks `share_history` on the owner |
| OwnTracks on a phone | Writes that phone's points; reads only the partner's latest position | Device token, checked in the `/owntracks` route |
| The owner in the admin UI (`/_/`) | Everything in the database | PocketBase superuser; the honest limit of any self-hosted app |
| Anyone outside the tailnet | Nothing | Listens on `127.0.0.1`; Tailscale sidecar only |

- **Pause** stops your position being shown at once. Points from the phone are still kept in your own history unless you also choose "Pause recording", which makes the server drop them. A pause shows your partner "Paused", never the last place before it.
- **Retention** is a nightly job that deletes your points older than your chosen period. Deleting is real: the row is gone at once, but it stays in older backups until they rotate out (7 nightly backups on the Pi, plus the NAS's Hyper Backup versions).
- **Device tokens** are random, stored only as a hash, and can be removed from the Devices screen if a phone is lost. They can't sign in to the web app.
- **Nothing leaves the Pi.** Tiles, fonts, map sprites and place names are served by Pusere. The page's Content Security Policy (from plasto) blocks requests to other hosts, so a library can't call home by accident.
- **Push notifications** go through the phone browser's push service (Google's for Chrome on Android), as in every plasto app. The payload is encrypted end to end, and Pusere keeps it short: "Alex asks where you are", with no coordinates in any notification.
- **Backups** are the database and the map file in `pb_data`, copied to the NAS like Reckon's. The NAS backup holds your location history too, so it stays on the NAS's private share.

## Data model

Seven collections on top of plasto's `users`, all defined in Go migrations. One install is one household: everyone signed in is a partner of everyone else.

| Collection | Fields | Notes |
| --- | --- | --- |
| `users` (plasto, extended) | color, share\_history, paused\_until, pause\_recording, keep\_days | plasto's role, name and push stay as they are |
| `devices` | user, name, token\_hash, last\_seen, battery, charging, app\_version | One per phone. The token is shown once, when the device is added |
| `points` | user, device, at, lat, lon, accuracy, altitude, speed, course, battery, charging, connection, trigger, source | Index on (user, at). `source = owntracks, ask, web, google or pusere (an imported export); import links imported points to their import, for undo.` `trigger` keeps OwnTracks' reason (ping, manual, reportLocation) |
| `positions` | user, point, at, lat, lon, accuracy, battery, charging, moving, place | One row per person, updated by a hook on every new point. The live map subscribes to this small collection, never to `points` |
| `asks` | from, to, status, expires, answered\_at, point | status = open, shared, declined or expired |
| `places` | name, lat, lon, radius, icon, by | Shared by the household. Used for names on cards and in history, later for arrive and leave alerts |
| `stays` | user, place, lat, lon, from, to | Filled by a job from points: anywhere someone stayed 10 minutes or more within 100 m. Shown as stops in History |

**Size:** OwnTracks in Significant mode sends roughly 200 to 1,000 points a day per phone. That is under a million rows a year for two people, about 100 to 200 MB of SQLite on the Pi, so no special storage is needed. A setting caps history per person anyway.

**Place names** come from your own `places` first, then the nearest town from a bundled [GeoNames](https://www.geonames.org/) list (cities with 1,000 or more people, CC BY 4.0). That is a few MB, searched in memory, with no online geocoder. Street addresses wait for version 2 (see there).

**Imports and exports** add one collection, `transfers`: user, kind (import or export), format (google-phone, google-records, google-semantic, pusere, gpx), file, status (preview, running, done, failed, undone), progress, counts, range, error. The file field holds the upload or the finished zip, deleted after use or after 7 days. A unique index on `points` (user, at) makes repeated imports safe.

## API routes

Most reads and writes use PocketBase's own collection API with the rules above. Custom routes live under `/api/app/`, as plasto's conventions say.

| Route | Who | What it does |
| --- | --- | --- |
| `POST /api/app/owntracks` | OwnTracks, Basic auth with a device token | Takes OwnTracks JSON (`_type: location`; ignores the rest and empty bodies). Stores a point, updates `positions`, and replies with the partner's latest `location` and `card` |
| `POST /api/app/asks` | Signed-in person | Opens an ask to the partner, or returns the one already open. Sends the push |
| `POST /api/app/asks/{id}/answer` | The person asked | `{share: true, lat, lon, accuracy}` or `{share: false}`. Stores the point with source = ask and notifies the asker |
| `GET /api/app/track?user=&from=&to=` | Signed-in person, if allowed to see that history | The route as GeoJSON, simplified for the zoom level, plus stays in that range |
| `GET /api/app/export.gpx` and `export.geojson` | Signed-in person, own history | Downloads a range |
| `POST /api/app/devices` | Signed-in person | Adds a device and returns its token and the OwnTracks setup once (the QR code) |
| `GET /maps/*` | Anyone who can load the web app | The PMTiles map file with HTTP Range requests, plus its fonts and sprites |

Import and export add four routes for the signed-in person's own data: `POST /api/app/imports` (upload a file; returns the preview), `POST /api/app/imports/{id}/confirm`, `POST /api/app/imports/{id}/undo`, and `POST /api/app/exports` (starts the all-data zip; it appears in `transfers` with a download link when it's ready).

Rate limits come from plasto. The `owntracks` route allows a burst big enough for a phone that empties its queue after a day offline.

## Libraries

Use plasto as the base: it already provides sign-in, roles, realtime, Web Push, scheduled jobs, nightly backups, the Tailscale sidecar and the locked-down container. On top of it, Pusere adds four libraries and two data files.

| Library or data | For | License |
| --- | --- | --- |
| [plasto](https://github.com/selfhostit/plasto) (PocketBase, Svelte 5, Tailwind 4) | The whole app skeleton | MIT |
| [OwnTracks](https://owntracks.org/) for Android | Background tracking on the phones | EPL-2.0 |
| [MapLibre GL JS](https://maplibre.org/) | Drawing the map, dots, routes and heatmaps in the web app | BSD-3-Clause |
| [pmtiles](https://docs.protomaps.com/pmtiles/maplibre) (JS) | Lets MapLibre read map tiles straight from one file on the Pi, using Range requests | BSD-3-Clause |
| [@protomaps/basemaps](https://github.com/protomaps/basemaps) + basemaps-assets | Map style in light and dark, with fonts and icons bundled in the image | BSD-3-Clause (style), OFL (fonts) |
| [paulmach/orb](https://github.com/paulmach/orb) (Go) | Distances, simplifying tracks, finding stays, GeoJSON output | MIT |
| [qrcode](https://www.npmjs.com/package/qrcode) (JS) | The OwnTracks setup QR code on the Devices screen | MIT |
| [Protomaps](https://protomaps.com/) basemap extract | The map itself: Belgium and its neighbours in full detail, the world at low zoom, in one `.pmtiles` file | ODbL (OpenStreetMap), credited on the map |
| [GeoNames](https://www.geonames.org/) cities1000 | Nearest-town names, offline | CC BY 4.0, credited in the app |

**Map file:** `pmtiles extract` cuts a region from Protomaps' free daily planet build. A country-sized extract is roughly 100 MB to a few hundred MB, so run it with `--dry-run` first to see the size. A low-zoom world layer (zoom 0 to 6) adds about 50 MB, so a trip abroad still shows a coarse map. `deploy/get-map.sh` downloads the file once into `pb_data/maps/`, and a yearly re-run refreshes it. It is left out of backups because it can be downloaded again.

**Left out on purpose:** Leaflet (MapLibre handles vector tiles and smooth zoom better), an online geocoder such as Nominatim or Photon (sends coordinates out, or is too heavy for the Pi in version 1), MQTT (needs a broker; HTTP mode is enough) and any map API that needs a key.

## Hosting on the Pi

Pusere runs on the Pi like Reckon, not on the Synology: the Pi is on 24/7, and the NAS is off from 01:00 to 06:30, which would leave a gap in the night's tracking.

- **Folder:** `/srv/docker/pusere/` in `pi-home-server`, with the release's `docker-compose.yml`, `docker-compose.tailscale.yml` and `tailscale-serve.json` kept byte-identical to the release, plus a local `docker-compose.glance.yml` for the dashboard, as Reckon does.
- **Port:** `127.0.0.1:8097` (8096 is Reckon). Add it to the ports table in the README.
- **Address:** `https://pusere.<tailnet>.ts.net`, from its own Tailscale sidecar with a real certificate, which push notifications and installing the app both need. No DSM reverse proxy entry, ever.
- **Memory:** plasto apps idle at about 30 MB; give it `mem_limit: 512m` for imports.
- **Backups:** `pusere/backup-exclude` leaves out the live `pb_data/*.db` (Pusere's nightly backups in `pb_data/backups/` are copied instead) and `pb_data/maps/` (downloaded again). `pb_data/exports/` is copied.
- **Health:** add Pusere's URL to `healthwatch.sh`, and an alert when either phone hasn't reported for 6 hours goes to that phone's owner, so a dead tracker gets fixed.
- **Updates:** published images for arm64 (`ghcr.io/selfhostit/pusere`), updated with `scripts/update.sh pusere`, and pinned to a release like the other apps.
- **Change log line** in the README when it goes in.

## Adding features later

Every feature is a small module with the same four parts, so adding one never means touching the others.

1. **Backend:** `backend/app/<feature>.go` with a `register<Feature>(app)` called from `app.Register`, holding its routes, hooks and jobs.
2. **Schema:** its own migration in `backend/migrations/`, adding collections or fields, never editing another feature's.
3. **Web app:** a folder `web/src/features/<feature>/` with its screen and a map layer if it draws on the map. A small list in `web/src/features/index.ts` adds its tab or its layer toggle.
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

1. **Skeleton:** create `selfhostit/pusere` from the plasto template, run `rename.sh` and `strip-demo.sh`, add this plan as `docs/plan.md`, and deploy the empty app to the Pi in `pi-home-server/pusere/`.
2. **Brand:** name, icon and the two person colors.
3. **Devices and OwnTracks:** `devices` with hashed tokens, the `/api/app/owntracks` route, `points` and `positions`, the QR setup, and a test that replays recorded OwnTracks payloads.
4. **The map:** MapLibre with the PMTiles file and the Protomaps style served from the Pi, `get-map.sh`, light and dark, and the OpenStreetMap credit.
5. **Now screen:** both people live, the cards, place names from GeoNames, and the stale warning.
6. **Ask:** `asks`, the push with Share and Not now, the answer page, expiry.
7. **Privacy controls:** pause, pause recording, share history, keep-for, delete a range, and API rule tests for every row of the privacy table.
8. **History:** the day view, simplified tracks, the time slider, stays (the job), and places.
9. **Export:** a range as GPX and GeoJSON, then the all-data zip and the optional monthly export.
10. **Google import:** the three formats as streaming readers with sample files in the tests, the preview, background import, skipping duplicates, undo, and importing a Pusere zip.
11. **Hosting polish:** healthwatch, Glance labels, backup-exclude, and the README rows in `pi-home-server`.
12. **README** with phone screenshots, and an entry in the selfhostit docs and installer if Pusere becomes one of the public apps.

## Version 2 ideas

All nine are agreed for version 2, each as one module from "Adding features later", built one PR at a time after version 1 runs on the Pi. The first five are taken from [Dawarich](https://github.com/Freika/dawarich)'s features; the last four use what already runs on the home server.

| Feature | What it does | Builds on |
| --- | --- | --- |
| Arrive and leave alerts | "Anna arrived at Work", per place and per person, opt-in by the person being tracked | OwnTracks regions sent with the `setWaypoints` command; the phone detects them itself, so it costs almost no battery |
| Visits | Suggested visits you confirm or reject, and a list of places with their visit counts | `stays` |
| Trips | A named range with its route, distance, time, notes and photos | History, plus Immich below |
| Statistics | Distance per month, countries and cities visited, days in each country, time at home | `points`, GeoNames |
| Map layers | Heatmap, "places I've been" (fog of war), all routes for a year | MapLibre layers |
| Immich photos on the map | Photos from Immich on the Pi shown on the day and trip where they were taken, and Immich's photo locations used to fill gaps in history | Immich API key, a worker |
| Home Assistant | Each person as a `device_tracker` in Home Assistant, for presence automations (lights off when you both leave) | A small route Home Assistant polls, or an MQTT bridge |
| Street addresses | "Bondgenotenlaan 10" instead of "near Leuven", looked up offline | A Belgium-only geocoder (Photon or a small Nominatim) on the Pi, only if the Pi has the memory to spare |
| More people | Family and friends with their own visibility per person | `shares` between people instead of "everyone sees everyone" |

## Progress and decisions

**Now:** step 1, the repo skeleton. **Next:** agree the open decisions below, then step 2. **Blocked:** nothing.

- [x] Name chosen: Pusere
- [x] Base chosen: plasto, hosted on the Pi with a Tailscale sidecar
- [x] Background tracking by OwnTracks in HTTP mode, no own Android app in version 1
- [ ] Default history retention: forever, or 2 years?
- [ ] Default for "Partner can see my history": on or off?
- [ ] Map region: Belgium and its neighbours in detail, plus the world at low zoom? Check the file size with `--dry-run`.
- [ ] Port 8097 on the Pi
- [ ] Public selfhostit app (docs, installer), or private to the home server for now?

**Risks**

- **Android kills the tracker.** Some phones, Samsung and Xiaomi especially, stop background apps despite the settings. Mitigation: the stale alert, plus the setup steps on [dontkillmyapp.com](https://dontkillmyapp.com/) for each phone model.
- **Tailscale turned off on a phone.** Points wait in OwnTracks' queue and arrive later, so history survives, but live position is stale until it reconnects.
- **Google's export formats change.** Google moved Timeline to the phone in 2024 and changed the export since. Each format has its own reader with sample files in the tests, and the preview shows what was found before anything is written.
- **A big import on the Pi.** Streaming keeps memory flat; the job runs in the background with progress, and can be undone.

**Sources:** [OwnTracks HTTP mode](https://owntracks.org/booklet/tech/http/) · [OwnTracks on Android](https://owntracks.org/booklet/features/android/) · [Dawarich](https://github.com/Freika/dawarich) · [Google Timeline export formats (Dawarich blog)](https://dawarich.app/blog/whats-inside-your-google-timeline-export/) · [Protomaps getting started](https://docs.protomaps.com/guide/getting-started) · [PMTiles for MapLibre](https://docs.protomaps.com/pmtiles/maplibre) · [plasto](https://github.com/selfhostit/plasto)
