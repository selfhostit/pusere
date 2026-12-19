# CLAUDE.md

Pusere is a private, self-hosted location app for two people, built on the plasto template: a Go
backend on PocketBase (`backend/`) serving a Svelte 5 + Tailwind web app (`web/`). Phones report
with OwnTracks in HTTP mode. The architecture, data model, privacy rules and build plan are in
`docs/plan.md`: read it before starting a step, and update it in the same PR as the change.

## Commands

- `make dev`: run the backend (:8090) and the web app (:5173) with live reload
- `make check` and `make test` must pass before every commit (Python: `cd workers && uv run pytest`)

## Conventions

- Database collections are defined in Go migrations under `backend/migrations`
  (`go run . migrate create <name>`), never only in the admin UI.
- Custom API routes live under `/api/app/`.
- Access is controlled with collection API rules. Users have a `role` (`owner` or
  `member`); use `@request.auth.role = "owner"` for owner-only actions.
- Notify people with `push.ToUser` or `push.ToEveryone` (`backend/push`) from hooks;
  sending runs in the background and never fails the request.
- Schedule recurring work with `jobs.MustAdd` (`backend/jobs`) in `app.Register`, not
  `app.Cron()` directly, so missed runs catch up and runs are recorded.
- Heavy work (ML, scraping, LLM calls) goes in a Python worker under `workers/` that uses
  `plasto_worker.Client`; workers write records, Go hooks react. Allow workers in API rules
  with `@request.auth.collectionName = "workers"`.
- `docs/first-feature.md` walks through adding a feature across every layer.
- Deploy files are in `deploy/` (see `docs/deploy.md`); `make smoke` runs the images with
  `deploy/docker-compose.yml` end to end, and CI runs it on every PR.
- Brand color and icons: `--color-brand-*` in `web/src/app.css`, files in `web/public/icons/`.
- Keep it simple: no new dependency or service without a clear need.

## Pusere's rules

- **Features are modules.** A feature lives in `backend/app/<feature>.go` (routes, hooks, jobs,
  registered from the feature list in `backend/app/features.go`), its own migrations, and
  `web/src/features/<feature>/` (listed in `web/src/features/index.ts`). Removing a feature means
  deleting its folder, its list entries and its migrations, nothing else.
- **One place for each thing (DRY).** Only `backend/points` writes points (with the (user, at)
  duplicate check and the `positions` update). Geometry lives in `backend/geo`, file formats in
  `backend/formats`, the visibility rule in `backend/access`, the map in `web/src/lib/map`. Use
  these; don't write a second version. Create each one in the step that first needs it.
- **Build only what the current step needs (YAGNI).** No code for later steps or version 2 ideas,
  no plugin system, no settings nobody asked for.
- **Simplest thing that works on a Pi (KISS).** SQLite through PocketBase, plasto's `jobs` for
  background work, plain Go and Svelte.
- **Privacy is enforced on the server.** Every rule in the plan's privacy table is a collection API
  rule or an `access` check, with a test. Locations never appear in notifications or logs, and the
  web app loads nothing from other hosts (map tiles, fonts and place names are served by Pusere).

## Git and GitHub

- Never add AI co-author or attribution lines to commits, PR descriptions, or GitHub comments
  (no `Co-Authored-By: Claude ...`, `Claude-Session: ...`, "Generated with Claude Code", or similar).
