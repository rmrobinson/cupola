# AGENTS.md

Instructions for coding agents working in this repository. `CLAUDE.md` imports this file, so edit this one. Read `README.md` for what Cupola is, the collector inventory, and the API surface. `docs/cupola-spec.md` is the original design spec.

## Commands

```bash
make build                                  # vendors frontend libs if needed, builds ./cupolad
./cupolad -config config.yaml               # run; start from config.example.yaml
go test ./...                               # all Go tests (make test adds -race and the frontend tests)
go test ./internal/collector/envcanada/...  # one package
node --test test/frontend/*.test.js         # frontend tests
make lint                                   # golangci-lint run ./...
```

Before you call a change done, run `make check`. It covers everything CI (`.github/workflows/ci.yml`) runs: the build, `go vet`, the Go tests with `-race`, the frontend tests, golangci-lint (config in `.golangci.yml`, version pinned in the workflow), `go mod tidy -diff`, and `govulncheck`. `make fmt` applies gofmt.

- The binary is `cupolad` (the systemd service name). The command package is `cmd/cupola`.
- The frontend has no bundler or build step. It is embedded from `cmd/cupola/frontend/`.
- `cmd/cupola/frontend/js/vendor/` is generated and gitignored. To upgrade it, bump the version variables in `Makefile` and run `make vendor-frontend`.

## Collectors

- Only one collector may own each `domain.DomainType`. Registering a second one is fatal at startup. `weather.current` has three possible sources and `main.go` picks the first one enabled: weatherserver, then Ecowitt, then Environment Canada.
- Notes, astro, and transit collectors are always registered. Transit agencies are managed through the API at runtime without a restart.
- A collector that reaches the public internet must implement `SetNetCheck(func() bool)` and skip fetches while the check reports down. `main.go` wires this up automatically. LAN sources (Ecowitt, dump1090/readsb, weatherserver) are not gated.
- A collector that polls for a widget domain must implement `collector.SubscriptionNotifiable`:
  - Give it a `wake chan struct{}` with a buffer of 1, selected next to the ticker. `OnSubscription()` sends without blocking (`select { case c.wake <- struct{}{}: default: }`), so repeated subscriptions collapse into one refresh.
  - Aggregate collectors (RSS, municipal, waterway) need one wake channel per source, and `OnSubscription()` nudges all of them.
  - Check `SetNetCheck` on the wake path as well as the ticker path.
- Parameterized domains fetch data only for active subscriptions. `transit.arrivals` is keyed `{agency}:{route}:{stop_id}`.
- Keep a collector package's exports minimal: usually `New(...)` plus deliberate option/config types. Provider clients, adapters, and request helpers stay private. Don't export functions that take or return unexported types. Tests inject fakes through private `newWith...` helpers, as `internal/collector/googlepollen` does.
- To add a municipality, add a parser sub-package under `internal/collector/municipal/`, not a new collector type. To add a waterway source, implement `GaugeSource`.
- SQLite holds only profiles, notes, transit agency config, and the GTFS cache. Don't store sensor, alert, or time-series data in it.
- Before writing or changing a parser, fetch the real source (`curl` the URL, or dump the device JSON) and build test fixtures from it. Guessing the payload shape has cost several rewrites here.

## Frontend

- No framework. Widgets are plain browser globals that register into `window.CupolaWidgets`. Copy the shape of an existing widget in `cmd/cupola/frontend/js/widgets/`.
- Every layout change must work at phone, tablet, and desktop widths, with both mouse and touch input: drag, resize, scroll, menus, and config controls. Desktop-only affordances (hover-only controls, for example) don't count.
- `municipal.events` is deliberately excluded from the alerts widget. It has its own widget.

## Security

- Escape any user or source text before putting it into HTML. Most widgets have a local `esc()` helper.
- The CSP blocks inline handlers and inline scripts. Use `addEventListener` instead of `onerror=` or `onclick=` attributes.
- Provider-hosted images need their origin added to `server.csp_img_src` in config.
- Secrets go in config through `${ENV_VAR}` interpolation. Never commit real keys. `*local.config.yaml` and `*local.test.config.yaml` are gitignored for local configs; `local.test.config.example.yaml` is a starting point.

## Git and Pull Requests

- Work on a branch and merge through a GitHub pull request. `main` is protected: PRs are squash-merged only, the branch must be up to date, and the `CI` check must pass.
- The PR title and body become the commit message on `main`. Keep subjects short, imperative, and capitalized, for example `Add on511 API key support and rate limiting`.
- Ask for explicit approval before running `git commit`.
- Never commit agent memory or local agent config (`memory/`, `MEMORY.md`, `.claude/`, `CLAUDE.local.md`) or `.env` files. They are gitignored, and CI fails if any are tracked. Durable project knowledge belongs in this file or `docs/`.
- `AGENTS.md` is the source of truth for agent guidance; `CLAUDE.md` only imports it.
- Anchor root-level paths in `.gitignore`: write `/cupola`, not `cupola`. The unanchored form also ignores `cmd/cupola/`.

## Not Built Yet

The config model has `collectors.imap` and `collectors.house` sections, and the `home` domain type exists, but the IMAP dispatcher, the IMAP handlers, and the house camera collector are not implemented. Don't assume they work. PWA offline behaviour is also unverified.
