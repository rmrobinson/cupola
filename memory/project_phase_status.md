---
name: Implementation phase status
description: Which of the 26 spec phases are done vs. remaining, plus out-of-spec additions
type: project
---

As of 2026-05-04 on branch `initial-setup`.

## Complete

| Phase | Description |
|-------|-------------|
| 1  | Domain types |
| 2  | Backend skeleton (config, registry, state store, SSE, chi router) |
| 3  | Domain registry + state endpoints |
| 4  | Subscription system |
| 5  | Core collectors (astro/ephem, ecowitt, envcanada weather) |
| 6  | Profile API + SQLite store |
| 7  | Tiles (pmtiles fetch-on-startup, cache, HTTP handler) |
| 8  | Frontend skeleton (grid, horizon gradient, SSE client, landing, profile, system alert banner) |
| 9  | Widget picker (domain eligibility; recently: alpha sort, Escape dismiss) |
| 10 | Core widgets (clock, weather-current, weather-forecast, moon-phase, sunrise-sunset) |
| 11 | Transit collectors + widget (GTFS static + GTFS-RT) |
| 12 | Map widget (radar-map: Leaflet + Protomaps, SSE markers) |
| 13 | ON511 traffic collector (incidents, cameras, road conditions + widgets) |
| 14 | dump1090/readsb ADS-B aircraft collector + widget |
| 16 | Solar weather collector + widgets (solar-activity, solar-forecast) |
| 18 | Municipal collector framework (generic HTTP-poll + EventsParser/AlertsParser interfaces, parser registry) |
| 19 | Municipal parsers: kitchener.snow (events), grca.flood (alerts), enova.power (alerts, XML POST API), kitchener.utilities (alerts, iframe source) |
| 22 | RSS, flag (canada.ca), and notes collectors |
| 26 | Kiosk mode (?profile=&kiosk=1, chrome suppression) |

## Remaining

| Phase | Description |
|-------|-------------|
| 15 | House collector (camera widget via WebRTC/go2rtc) — marked deferred in config |
| 17 | Waterway collector (GRCA parser, gauge auto-selection, widget, alert promotion) |
| ~~20~~ | ~~Alerts widget (aggregates weather.alerts, transit.alerts, municipal.alerts)~~ — **complete 2026-05-04** |
| ~~21~~ | ~~Municipal events widget~~ — **complete 2026-05-04** |
| 23 | IMAP dispatcher (shared inbox, EmailHandler interface) |
| 24 | IMAP handlers (upgrade kitchener.snow + grca.flood to email ingestion) |
| 25 | PWA (manifest, service worker, offline state) |

## Out-of-spec additions
- Waste collection widget + collector (reads local JSON schedule file; added 2026-05-04)
- Phase 27: GTFS agency management via DB — move transit agency config from YAML into SQLite; UI CRUD for agencies; dynamic reload without restart. Steps: DB schema + store methods → startup YAML migration → AgencyManager (RWMutex, dynamic collector reload) → 5 REST endpoints → frontend settings panel → config.yaml deprecation.

**Why:** Phases 17–21 form a natural cluster (waterway + municipal + their widgets + alerts aggregation). Phases 23–24 depend on 18–19. Phase 25 (PWA) is independent polish.

**How to apply:** When starting the next session, suggest picking up at Phase 17 (waterway collector) — the last piece of the 17–21 cluster. After that, phases 23–24 (IMAP) or 25 (PWA) are natural next steps.
