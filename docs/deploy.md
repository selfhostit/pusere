# Deploy

A pusere app runs as one container on any Linux machine with Docker: a NAS, a
Raspberry Pi, a small server. Workers run next to it or on other machines.
Tailscale gives your devices an `https://` address for it without opening
anything to the internet.

```
 phone / laptop ──Tailscale──▶ tailscale sidecar ──▶ app (PocketBase + web app) ── pb_data/
                                                       ▲
                     worker on the same machine ───────┤  (records through the API)
                     worker on a Pi ──Tailscale────────┘
```

Two images are published for amd64, arm64 and armv7: `ghcr.io/selfhostit/pusere` (the
app) and `ghcr.io/selfhostit/pusere-worker` (the Python workers). A release tag like
`v1.2.0` publishes `:1.2.0`, `:1.2`, `:1` and `:latest` of both; installs follow the
major version (`:0`), so they only update to a release and never to a new major
version on their own. Every push to `main` publishes `:edge` and the commit
hash, for trying out what's next. Each image comes with a signed
[provenance attestation](#check-where-an-image-came-from).

## Install

On the machine, as a user that can run `docker`:

```sh
curl -fsSL https://raw.githubusercontent.com/selfhostit/pusere/main/deploy/install.sh | sh
```

This creates `~/pusere` with the compose files, a `.env` and a `pb_data` folder
for the database, asks for a Tailscale auth key (press Enter to skip, or set an
empty `TS_AUTHKEY=` to skip the question), and starts the app. Pass a folder to
install elsewhere: `... | sh -s /srv/pusere`.

Then open the app and create your account with the setup code the installer shows
(it is also in `docker compose logs app`); you become the owner. Only someone who can
see the machine has the code, so finish setup before or after making the app public,
whichever suits you.
Without Tailscale it is only reachable on the machine itself, at
http://localhost:8090 (the port is bound to `127.0.0.1` on purpose). When something
else already has 8090, a new install takes the next free port and says so; `.env`
keeps it from then on.

Settings live in `.env`: time zone, port, Tailscale, the worker account and the
image version. Change them and run `docker compose up -d` in the folder (or the
install script again).

## The map

Pusere serves its own map, so phones never load tiles from anyone else. Download it
from the folder with `docker-compose.yml` and `.env`, either before the first start or
after it (reload Pusere to see the map):

```sh
# your area in full detail: west,south,east,north (https://bboxfinder.com)
echo 'PUSERE_MAP_BBOX=4.74,51.83,5.55,52.26' >> .env
sh get-map.sh   # deploy/get-map.sh in the repo
```

`PUSERE_MAP_BBOX` is required. `PUSERE_MAP_WORLD_ZOOM` (5 by default) sets how far you can
zoom into the rest of the world: 5 shows countries and big cities.

It extracts your area and the world at low zoom from
[Protomaps](https://docs.protomaps.com/basemaps/downloads)' daily OpenStreetMap build,
plus the fonts and icons, into `pb_data/maps` (a town and its surroundings is a few
tens of MB). It needs Docker and curl, and runs the `pmtiles` tool in a container
(amd64 and arm64). Run it again about once a year to refresh the map. `pb_data/maps`
doesn't need to be backed up: it can always be downloaded again.

## Remote access with Tailscale

1. In the [Tailscale admin console](https://login.tailscale.com/admin/dns), turn on
   **MagicDNS** and **HTTPS Certificates**.
2. Create an [auth key](https://login.tailscale.com/admin/settings/keys) and paste it
   when the install script asks. It is only used for the first sign-in; the
   sidecar keeps its login in `tailscale/`.
3. The app is now at `https://pusere.<your-tailnet>.ts.net` (the script prints it).
   The first visit can take a few seconds while the certificate is issued.

On a phone, install the Tailscale app, open that address and add it to the home
screen. Push notifications need this HTTPS address. Type it with `https://`: the app
answers only there, and plain `http://` is sent on to it.

To add Tailscale later, set `TS_AUTHKEY` and uncomment the `COMPOSE_FILE` line in
`.env`, then run `docker compose up -d`. `TS_HOSTNAME` sets the name.

### Keep it on your tailnet

Pusere ships no public setup. Never put it behind a public reverse proxy, a Tailscale
Funnel or any other route from the internet. The app listens on `127.0.0.1` only, so
only your tailnet reaches it, through the Tailscale sidecar.

## Updates and versions

```sh
cd ~/pusere && docker compose pull && docker compose up -d
```

Updates bring the newest 0.x release, listed with what changed in
[CHANGELOG.md](../CHANGELOG.md). Running the install script again also refreshes the
compose files from the newest release (or from `PUSERE_REF`, a tag or branch), which is
how an install moves to a new major version. To stay on a release line, or go back to a release, set
`PUSERE_IMAGE` (and `PUSERE_WORKER_IMAGE`) in `.env` to a tag, like
`ghcr.io/selfhostit/pusere:1` (every 1.x) or `ghcr.io/selfhostit/pusere:1.2.0`. Use `:edge`
to follow `main`. Database migrations run on start, so take a backup before going back
across one.

### Check where an image came from

Every published image has a signed attestation that says which workflow run, in which
repository and at which commit, built it. With the [GitHub CLI](https://cli.github.com):

```sh
gh attestation verify oci://ghcr.io/selfhostit/pusere:latest --repo selfhostit/pusere
```

It fails if the image was not built by this repository's CI, for example if someone pushed one by hand.

Each image also carries a software bill of materials (SBOM): the list of every package
inside it, for checking against a new vulnerability yourself:

```sh
docker buildx imagetools inspect ghcr.io/selfhostit/pusere:latest --format '{{ json .SBOM }}'
```

### Releasing

Add what changed under a new version in `CHANGELOG.md`, merge, then publish a GitHub
release with a tag like `v1.2.0` (Releases > Draft a new release) and paste the changelog
entry as its notes. CI tests it, publishes the images and attests them. For a new major
version, also change the image tags in `deploy/docker-compose.yml` (`:0`) in the same
release.

### Security checks

[`security.yml`](../.github/workflows/security.yml) runs on every pull request, every push
to `main` and every Monday: CodeQL on the Go, web, Python and workflow code, govulncheck on
the Go code the app can reach, Grype on the web and worker dependencies and on the released
images (it fails on a known high or critical vulnerability that has a fix), GitHub's dependency review on new dependencies, and gitleaks on the whole
history. The containers run read-only as a normal user without capabilities. How to report
a problem: [SECURITY.md](../SECURITY.md).

## Backups and restore

The app backs up the database and uploads every night at 03:00 and keeps the
last 7, in `pb_data/backups`. A backup on the same disk doesn't survive the disk,
so copy `pb_data` somewhere else too (Hyper Backup on a Synology, `rsync`, or S3
storage set in the admin UI under Settings > Backups). Leave out the live `*.db` files
and `pb_data/maps`: the nightly backups hold the database, and the map can be downloaded
again. Leave out the `tailscale` folder as well: it holds the machine's Tailscale key,
which lets whoever has it join your tailnet as that machine.

The copies hold your whole location history, so keep them private, and encrypt any copy
that leaves the machine. The optional monthly export goes to `pb_data/exports/<user id>/`,
where your copy can pick it up.

To restore, open the admin UI (`/_/`), go to Settings > Backups and restore one.
To move to another machine, stop the app, copy the whole folder, and start it
there.

## Imports

A Google Timeline import accepts files up to 2 GB. The upload is kept in `pb_data/imports`
only until it has been read, then it is deleted. Exports are zips you download; the
optional monthly export is described under Backups.

## Health

`/api/health` answers while the app is running, for your own monitoring. In the app, a
phone that hasn't made contact for 3 hours is marked on the Now screen. A phone that lies
still keeps making contact, by sending its last location again.

## Workers

### Next to the app

1. In the admin UI, open the **workers** collection and add one with a name and a
   password.
2. In `.env`, set `PUSERE_WORKER` and `PUSERE_WORKER_PASSWORD` and uncomment
   `COMPOSE_PROFILES=worker`.
3. Run `docker compose up -d`.

It runs `workers/worker.py`, the starting point for your own worker. To run another
one, set `PUSERE_WORKER_SCRIPT` in `.env`, for example to `camera.py`. Every `.py`
file in `workers/` and every dependency you add with `uv add` is in the worker image.

### On another machine

Join the machine to your tailnet, then point the worker at the app's tailnet
address:

```sh
docker run -d --name worker --restart unless-stopped \
  -e PUSERE_URL=https://pusere.<your-tailnet>.ts.net \
  -e PUSERE_WORKER=camera -e PUSERE_WORKER_PASSWORD=... -e TZ=Europe/Athens \
  ghcr.io/selfhostit/pusere-worker python camera.py
```

## Synology NAS

Needs DSM 7.2 or later with **Container Manager** installed.

1. In Control Panel > Terminal & SNMP, enable SSH, then sign in with
   `ssh you@nas.local`.
2. Install into a shared folder, with `sudo` because Docker on DSM needs it:
   ```sh
   curl -fsSL https://raw.githubusercontent.com/selfhostit/pusere/main/deploy/install.sh | sudo sh -s /volume1/docker/pusere
   ```
   The data stays owned by your DSM user (`PUID` and `PGID` in `.env`), so you can
   see and back it up in File Station.
3. The containers show up in Container Manager, where you can see their logs and
   restart them. Update from SSH as above.

## Raspberry Pi

Use a Pi 4 or 5 with the 64-bit Raspberry Pi OS (Lite is enough).

```sh
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER   # then sign out and back in
```

Then run the install script as above to host the app on the Pi, or follow
[On another machine](#on-another-machine) to use the Pi only for workers, with
Tailscale installed on the Pi itself
(`curl -fsSL https://tailscale.com/install.sh | sh && sudo tailscale up`).

Hardware a worker needs, like a Hailo accelerator or a camera, is passed to its
container with `devices:` in compose (or `--device /dev/hailo0` with `docker run`).
Large services such as Frigate run as their own containers next to the worker.

## Check a deploy

`make smoke` builds both images, deploys them with `docker-compose.yml` in a
scratch folder, signs up an owner, runs one round of the worker and checks that
it reported in. CI runs the same script on every pull request.
