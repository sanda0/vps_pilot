## What and why

<!-- What does this change, and why? Link the issue: "Closes #123". -->

## How to test

<!-- Steps a reviewer can follow, or the tests that cover it. -->

## Checklist

- [ ] Fits [SCOPE.md](https://github.com/sanda0/vps_pilot/blob/main/SCOPE.md) (the hub sends command names, never command strings)
- [ ] One concern; under 1000 changed lines, each commit under 200
- [ ] `make lint test` passes
- [ ] Tests added or updated
- [ ] User-facing change? A line under `## Unreleased` in CHANGELOG.md
- [ ] Breaking change (protocol, config fields, settings, migrations)? Described above
