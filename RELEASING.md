# Releasing VPS Pilot

How VPS Pilot is versioned and released, and what that means for your pull
requests. Only maintainers tag releases, but every contributor helps by keeping
`main` releasable and the changelog current.

## Versions

- The hub, the agent and the dashboard share **one version** and are released
  together from one Git tag: `vMAJOR.MINOR.PATCH` (for example `v0.2.0`).
- We follow [Semantic Versioning](https://semver.org). While the version is
  `0.x`:
  - **MINOR** (`0.2.0` → `0.3.0`): new features, and anything that breaks
    users (a protocol change old agents can't speak, a renamed setting or flag,
    a migration that can't be undone).
  - **PATCH** (`0.2.0` → `0.2.1`): bug and security fixes only.
- From `1.0.0`, what users rely on stays the same until `2.0.0`: see
  [What 1.x promises](#what-1x-promises).
- Release candidates use the dotted form: `v0.2.0-rc.1`, `v0.2.0-rc.2`. The
  release workflow marks tags containing `alpha`, `beta` or `rc` as
  pre-releases.
- Tags are permanent. A pushed tag is never moved or deleted; a broken release
  is fixed by the next patch.
- `v0.0.1` to `v0.0.5` are milestone tags added after the fact. They have no
  published binaries.

## What 1.x promises

[Versions and compatibility](https://vpspilot.dev/docs/compatibility/) tells
users what they can rely on. In short, from `1.0.0` a minor or patch release
never removes, renames or changes the meaning of:

- a message or field of the [agent protocol](docs/PROTOCOL.md): any 1.x agent
  works with any 1.x hub, in both directions;
- a `config.vpspilot.json` field;
- a hub or agent setting: environment variables and command-line flags;
- an MCP tool's name or arguments.

A change that breaks one of these needs `2.0.0`. To rename something, add the
new name and keep the old one working. New things are optional, with a default
that keeps the old behaviour. The only exception is a security problem that
can't be fixed another way, and that goes in the upgrade notes.

Not covered: the `/api/v1` HTTP API, the database schema, and the wording of
logs, errors, alerts and MCP results.

## What this means for your pull request

1. **Work against `main`.** There are no `develop` or long-lived release
   branches. `main` must always be releasable: every PR builds and passes
   `make lint test`.
2. **Hide unfinished features.** A feature split over several PRs can land in
   pieces, but the dashboard must not offer it until it works end to end (show
   its buttons disabled with a "Coming soon" label until then).
3. **Add a changelog line.** If your PR changes what users see or do, add one
   line under `## Unreleased` in [CHANGELOG.md](CHANGELOG.md), in the right
   group: Added, Changed, Deprecated, Removed, Fixed or Security. Docs,
   website and CI changes don't need one.
4. **Say when something breaks.** If an upgrade needs more than replacing the
   binaries (all agents must be upgraded, a setting is renamed, a migration
   rewrites data), add it under `### Upgrade notes` in the `Unreleased`
   section and mention it in the PR description.
5. **Keep old agents working.** Users upgrade the hub first and their agents
   later. A new hub must work with agents from the previous minor release, and
   from `1.0.0` with every 1.x agent. A new agent must work with those hubs
   too:
   - add new message types or optional fields instead of changing existing
     ones (both sides ignore types they don't know);
   - never rename or remove a field or message type an older agent uses; mark
     it deprecated in [docs/PROTOCOL.md](docs/PROTOCOL.md) and remove it one
     minor release later, or from `1.0.0` in the next major one;
   - update `docs/PROTOCOL.md` in the same PR as the code.

   CI runs each PR's hub and agent against the latest release, in both
   directions (`make compat`). When you add a message, add a check for it to
   `test/compat/compat.mjs`.
6. **Keep config files working.** New `config.vpspilot.json` fields are
   optional with a default. A file that worked in one release keeps working in
   the next. The same goes for settings, flags and MCP tool arguments.
7. **Migrations go forward.** They run on every hub start. Write the
   `down.sql` too, but don't rely on it, and don't add destructive migrations
   in a patch release.
8. **Document unreleased features carefully.** The website deploys from `main`
   on every merge, so it describes `main`, not the last release. Mark docs for
   a feature that isn't released yet with `{{< callout soon >}}`.

## How a release happens (maintainers)

Minor releases ship when a milestone is done, about every 4 to 6 weeks. The
planned order is one theme per release (finish monitoring, run commands, logs,
backups, cron), then `1.0.0`.

1. **Release PR.** Rename `## Unreleased` in `CHANGELOG.md` to
   `## vX.Y.Z - YYYY-MM-DD` and start a new empty `## Unreleased` above it.
   Bring the website up to date with the release in the same PR:
   - set `version` in `site/hugo.toml` to `vX.Y.Z` (shown next to the logo);
   - for each feature in this release, remove its `{{< callout soon >}}`
     notes in `site/content/docs/`, its "Coming soon" status in
     `site/content/docs/scope.md`, and any "coming soon" text or badge on the landing page
     (`site/layouts/index.html`);
   - update any page that describes what changed (limits, install steps);
   - retake every website screenshot of a screen the release changed, and the
     video tour (`site/static/tour.mp4`, `docs/tour.webp`) if it no longer
     looks like the dashboard.
2. **Release candidate.** After the PR is merged:

   ```sh
   git switch main && git pull
   make lint test
   git tag -a v0.2.0-rc.1 -m "v0.2.0-rc.1"
   git push origin v0.2.0-rc.1
   ```

3. **Test it on a real VPS.** Upgrade a hub that has existing data, check that
   an agent from the previous release still connects, enroll a new agent, and
   look at the charts, alerts and projects. During this short freeze, only
   fixes merge to `main`; tag `rc.2` and so on as needed.
4. **Release.** Tag the tested commit (`git tag -a v0.2.0 -m "v0.2.0"`) and
   push the tag.
5. **Release notes.** Replace the generated notes on the GitHub Release with
   the changelog section, upgrade notes first.

Pushing a `v*.*.*` tag runs
[.github/workflows/release.yml](.github/workflows/release.yml). It builds the
hub with the dashboard embedded and the static agent, both for Linux amd64
and arm64, then creates the GitHub Release with the archives.

### Patch releases

- **If `main` has only fixes since the release:** merge the fix, add its
  changelog line, and tag `vX.Y.(Z+1)` on `main`.
- **If `main` already holds unreleased features:** branch from the release
  tag (`git switch -c release/0.2 v0.2.0`), cherry-pick the fix from `main`
  (via a PR into `release/0.2`), and tag the patch on that branch. Only the
  latest minor release gets patches.
