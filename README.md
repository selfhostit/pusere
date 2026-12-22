<div align="center">

<img src="docs/logo.png" width="420" alt="Two smiling map pins, one blue and one pink, waving at each other across a folded map with a dotted route between them">

# Pusere

**Where you both are, on your own server.**

[![CI](https://github.com/selfhostit/pusere/actions/workflows/ci.yml/badge.svg)](https://github.com/selfhostit/pusere/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/selfhostit/pusere)](https://github.com/selfhostit/pusere/releases/latest)
[![License: MIT](https://img.shields.io/github/license/selfhostit/pusere)](LICENSE)

</div>

Pusere is a private location app for two people. Each phone reports its location in the
background with [OwnTracks](https://owntracks.org/), so you see where the other is right
now and where you have been, like Google Maps location sharing and Timeline. Tap **Ask**
and your partner shares a fresh location with one tap, or doesn't. It imports your Google
Timeline history and exports everything in open formats.

It runs as one small container on your own hardware, only on your
[Tailscale](https://tailscale.com/) network, with the map served from the same machine:
your locations never go to anyone else. It is built on
[plasto](https://github.com/selfhostit/plasto).

<table>
  <tr>
    <td align="center" width="25%"><img src="docs/images/screens/now.png" alt="Two people on a map of Florence, with a card for each and an Ask button"><br><sub><b>Now.</b> Both of you, live.</sub></td>
    <td align="center" width="25%"><img src="docs/images/screens/ask.png" alt="A request above the map in dark mode: Sam asks where you are, with Share my location and Not now"><br><sub><b>Ask.</b> They choose to share, or not.</sub></td>
    <td align="center" width="25%"><img src="docs/images/screens/history.png" alt="One day as a route on the map, with its stops and a time slider"><br><sub><b>History.</b> Your routes and stops, by day.</sub></td>
    <td align="center" width="25%"><img src="docs/images/screens/settings.png" alt="The Settings screen with notifications, phones and privacy"><br><sub><b>Settings.</b> Pause, export or delete.</sub></td>
  </tr>
</table>

The architecture, the privacy model and the build plan are in [docs/plan.md](docs/plan.md).

## Quick start

You need [Go](https://go.dev/dl/) 1.27+, [Node](https://nodejs.org) 22+ and
[uv](https://docs.astral.sh/uv/) (for the Python workers).

```sh
make setup   # install dependencies
make dev     # backend on :8090, web app with live reload on http://localhost:5173
```

Open the app and create your account with the setup code that `make dev` prints:
you become the **owner** and can also sign in to the admin UI at http://localhost:8090/_/ with the same
email and password. Add more people in the app: open **Settings > People**, add their name and email, and send them the message it shows with their password.

## What it does

- **Now:** a live map with each of you as a marker in your own colour, and a card for each
  with the place, how long ago the phone reported, the battery and the accuracy.
- **Ask:** tap Ask on your partner's card. They get a notification with **Share** and
  **Not now**. Sharing sends one fresh location, and the request closes after 15 minutes.
- **History and Ask for a day:** each person's route and stops for any day, with a time
  slider. Your partner never browses your history. They can ask for one day, and you
  choose to share that day or not.
- **Privacy:** pause sharing for an hour, until tomorrow or until you turn it back on;
  keep your history forever, for 2 years, 1 year or 30 days; delete any days of it.
- **Export:** any days as GPX, GeoJSON or CSV, or everything in one zip.
- **Import from Google Timeline:** bring in your own history. You see a preview before
  anything is saved, and you can undo an import in one tap.
- **Phones:** add a phone and set up OwnTracks from a QR code or a link.

## Install on your server

Follow [docs/deploy.md](docs/deploy.md). You need:

- **Docker**, on any Linux machine that stays on, such as a NAS, a Raspberry Pi or a server.
- **A Tailscale account**, so your phones and computers can reach Pusere.
- **One run of `deploy/get-map.sh`** to download the map for your area.

## Set up a phone

In Pusere, open **Settings** and tap **Add a phone**: it goes through these steps and
says when the first location arrives.

1. Install **Tailscale** on the phone, sign in, and turn on **always-on VPN** in Android's
   settings.
2. Install **OwnTracks** from the Play Store or F-Droid, and allow it the location **all the
   time**. In its **Preferences > Remote Control**, turn on **Allow external configuration**:
   since OwnTracks 2.6 it takes a setup from a code or link only with this on. You can turn
   it off again afterwards.
3. In Pusere, open **Settings**, add a phone, and scan the QR code with OwnTracks.
   Or open the link on the phone.
4. Turn **battery optimisation off** for OwnTracks. Some phones stop it anyway; see
   [dontkillmyapp.com](https://dontkillmyapp.com/) for your make.
5. Install the Pusere web app to the home screen from your Pusere address (it starts with
   `https://pusere.`), then turn on **notifications** in **Settings**. Ask needs them.

## Privacy

- **Your data stays on your server.** It lives in `pb_data` on your own machine. There are
  no analytics, no Google services and no third-party map service.
- **Only on your tailnet.** Pusere listens on the machine only, and your phones reach it
  through Tailscale. It is never put on the internet.
- **The map is served locally.** Tiles, fonts and place names come from Pusere, so phones
  load nothing from other servers.
- **Others never browse your history.** Your partner sees your live position unless you
  have paused, and sees a day of your history only when you share that day after they ask.
- **Pause and delete are enforced on the server,** not only in the app, and push
  notifications carry no locations.

## License

MIT
