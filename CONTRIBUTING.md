# Contributing to VPS Pilot

Thanks for helping. This guide covers what to work on, how to run the
project locally and what a pull request needs before it can be merged.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
To report a security problem, don't open an issue: follow
[SECURITY.md](SECURITY.md).

## Before you start

- Read [SCOPE.md](SCOPE.md). It lists what VPS Pilot does, what belongs in
  other tools and the rules every change must keep (the hub sends command
  names, never command strings).
- For anything bigger than a small fix, open an issue first so we can agree on
  the approach before you write code.
- Issues labelled
  [good first issue](https://github.com/sanda0/vps_pilot/labels/good%20first%20issue)
  are a good place to start. Comment on one to claim it.

## Repository layout

| Folder    | What it is                                         |
| --------- | -------------------------------------------------- |
| `server/` | The hub: Go, SQLite, serves the API and embedded UI |
| `client/` | The dashboard: React + TypeScript                  |
| `agent/`  | The agent that runs on each server: Rust           |
| `docs/`   | The hub ↔ agent [protocol](docs/PROTOCOL.md), the [MCP server](docs/MCP.md) and build notes |
| `site/`   | The website and docs at vpspilot.dev (Hugo)        |

## Running it locally

You need Go, Rust (stable), [Bun](https://bun.sh) and `make`. From the repo
root:

```sh
cp server/.env.example server/.env
make install migrate superuser       # one-time setup
make dev                             # hub on :8080 + dashboard on http://localhost:5173
```

To connect an agent, open the dashboard, go to **Nodes → Add node**, copy the
join token and run:

```sh
make agent VPS_PILOT_TOKEN=vpsp1...      # later runs are just `make agent`
make agent PROJECT_DIRS=~/vpspilot-demo  # look for projects only there
make agent-reset                         # forget the enrollment
```

`make help` lists every task.

## Working on the website

The website and docs at [vpspilot.dev](https://vpspilot.dev) live in [`site/`](site/) and are built with [Hugo](https://gohugo.io) **v0.167.0** (the standard edition is enough; no Node needed). On Ubuntu, install that exact version from the release:

```sh
curl -fsSLO https://github.com/gohugoio/hugo/releases/download/v0.167.0/hugo_0.167.0_linux-amd64.deb
sudo apt install ./hugo_0.167.0_linux-amd64.deb
```

Then `make site-dev` previews it at http://localhost:1313 and `make site-build` builds it into `site/public/`. Pushes to `main` that touch `site/` deploy it to GitHub Pages.

## Making a change

1. Fork the repo and branch from `main`.
2. Keep the change to **one concern**. No drive-by refactors or reformatting.
3. Add or update tests for what you changed.
4. If users will notice the change, add one line under `## Unreleased` in
   [CHANGELOG.md](CHANGELOG.md). [RELEASING.md](RELEASING.md) explains the
   groups and when a change counts as breaking.
5. Run `make fmt lint test` and make sure it passes.

### Size limits

Small pull requests get reviewed faster, so:

- A pull request stays **under 1000 changed lines**, and each commit **under
  200** (additions + deletions, tests included; lockfiles and sqlc-generated
  code don't count). Check with `git diff --stat main...HEAD` and
  `git show --stat <commit>`.
- Each commit builds and passes tests on its own, so the PR can be reviewed
  commit by commit.
- If a change is bigger than that, split it into a stack of pull requests that
  each work on their own (for example agent → hub → dashboard), and describe
  the stack in the issue first.

### Commit messages

Start the subject with the area you changed, in the imperative, for example
`agent: read service details from systemd` or
`dashboard: show the last run of each cron job`. Explain the *why* in the body
when it isn't obvious.

## Opening the pull request

Fill in the pull request template. CI runs the Go, Rust and dashboard checks
and builds the Docker image; a maintainer reviews once it's green. Unfinished
features can land in pieces, but the dashboard must not offer them until they
work end to end.

## License

By contributing, you agree that your contributions are licensed under the
project's [license](LICENSE).
