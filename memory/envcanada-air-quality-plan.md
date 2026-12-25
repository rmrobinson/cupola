# Environment Canada Air Quality Plan

Goal: extend the existing Environment Canada weather collector support with AQHI air quality data.

Source pages:
- Ontario summary: https://weather.gc.ca/airquality/pages/provincial_summary/on_e.html
- Detail page example for Kitchener: https://weather.gc.ca/airquality/pages/onaq-030_e.html
- Province/territory summary URL pattern appears to be:
  `https://weather.gc.ca/airquality/pages/provincial_summary/{province-lower}_e.html`

## Current Repo Context

- Environment Canada collectors live in `internal/collector/envcanada/`.
- Existing collectors cover forecast, hourly forecast, alerts, and solar.
- `cmd/cupola/main.go` registers EC weather collectors from `collectors.weather_envcanada`.
- Existing weather domain types are in `internal/domain/types.go` and `internal/domain/weather.go`.
- There is no air quality domain yet.
- Existing weather station discovery is not directly reusable as-is for AQHI because AQHI has a separate city/location list, but the station catalog fetch/cache should be shared to avoid repeated all-province scrapes.

## Proposed Data Model

Add a new domain type:

```go
DomainWeatherAirQuality DomainType = "weather.air_quality"
```

Add a weather state type:

```go
type WeatherAirQuality struct {
    StateBase
    Location string `json:"location"`
    Province string `json:"province"`
    SourceURL string `json:"source_url"`
    Observed *AQHIValue `json:"observed,omitempty"`
    Forecasts []AQHIForecastPeriod `json:"forecasts"`
    IssuedAt time.Time `json:"issued_at,omitempty"`
    CalculatedAt time.Time `json:"calculated_at,omitempty"`
}

type AQHIValue struct {
    Value *int `json:"value,omitempty"`
    Risk string `json:"risk,omitempty"`
}

type AQHIForecastPeriod struct {
    Label string `json:"label"`
    Max *AQHIValue `json:"max,omitempty"`
}
```

Shape can be adjusted after inspecting detail-page fields more closely, but keep AQHI separate from forecast/alerts because its units and lifecycle are different.

## Config

Extend `EnvCanadaWeatherConfig` in `internal/config/config.go`:

```yaml
weather_envcanada:
  enabled: true
  air_quality_enabled: true
  # Optional override. If omitted, try nearest AQHI site discovery.
  air_quality_province: ON
  air_quality_location: Kitchener
  poll_interval_air_quality: 30m
```

Support explicit province/location as the deterministic override. If omitted, do nearest AQHI site discovery by matching AQHI site names against existing Environment Canada weather station names in the same province.

Avoid making all-province AQHI scraping part of normal startup. Use the configured/local province first, derived from lat/lon with the existing rough province helper or by reusing the nearest weather station's province if available.

## Shared Discovery/Caching

Do not duplicate station retrieval. Refactor `internal/collector/envcanada/station.go` so discovery exposes a shared station catalog:

```go
type StationCatalog struct {
    Stations []ECStation
}

func provinceStations(province string) ([]ECStation, error)
func allStations() ([]ECStation, error)
```

Implementation notes:
- Keep the current package-level cache behavior, but cache per-province station lists as well as the final nearest station.
- Existing forecast/hourly/alerts collectors should use the same shared functions.
- AQHI discovery should call the per-province station list, not trigger a second all-province scrape.
- Use a single HTTP client and timeout pattern consistent with existing code.
- Failed fetches should not poison the cache; successful province results can be retained for the process lifetime.

AQHI site catalog:
- Add a similar per-province cache for parsed AQHI summary rows.
- Normal AQHI collector operation fetches the selected province summary page on its interval because that contains the changing AQHI values.
- Static-ish site matching can reuse parsed row names from the same summary response, so discovery and data fetch should be combined where practical.
- Do not fetch every province's AQHI page unless a future feature explicitly needs a national AQHI catalog.

## Collector

Add `internal/collector/envcanada/air_quality.go`.

Collector behavior:
- `ID() == "envcanada.air_quality"`
- `Domain() == domain.DomainWeatherAirQuality`
- implement `SetNetCheck(func() bool)`
- implement `OnSubscription()`
- match the Start/ticker/wake/PublishSystem pattern used by `ForecastCollector`
- skip fetches while internet connectivity checker reports down
- default interval: `30m` or `1h`

Parsing:
- Build summary URL from province.
- Fetch `https://weather.gc.ca/airquality/pages/provincial_summary/{province-lower}_e.html`.
- Parse HTML using `golang.org/x/net/html`, not regex.
- Find the row matching configured location by normalized text.
- Extract:
  - observed AQHI value
  - observed risk label/category
  - forecast period labels from table headers
  - forecast max AQHI values and risk labels
  - issued-at footnote if available
  - detail/source URL from the location link
- Consider fetching the detail URL for more precise calculated/issued timestamps if the summary page is insufficient.

Location matching:
- Normalize whitespace, punctuation, apostrophes, and case.
- For auto-discovery, match AQHI site names against shared EC weather station names within the same province.
- Match tiers:
  - exact normalized name
  - AQHI name contained in station name, or station name contained in AQHI name
  - token overlap score with a confidence threshold
  - small alias table only for known high-value mismatches
- Assign AQHI site coordinates from the best station match only when confidence is high enough.
- Pick the nearest geolocated AQHI site to configured lat/lon.
- Log the selected AQHI site and matched weather station so bad matches are visible.
- If not found, return an error listing parsed AQHI locations for that province.
- Beware of sub-location cases such as Toronto/Hamilton rows or multi-word names.

## Wiring

Update `cmd/cupola/main.go` in the existing `weather_envcanada` block:
- derive AQHI interval from config with default
- register `envcanada.NewAirQualityCollector(...)` when `air_quality_enabled` is true
- if `air_quality_location` is set, use it directly
- if `air_quality_location` is omitted, auto-discover the nearest AQHI site from the configured lat/lon using the shared station catalog and AQHI province summary
- if auto-discovery has no confident match, publish a clear system error listing available AQHI site names and ask for explicit config

## Frontend

Add `cmd/cupola/frontend/js/widgets/weather-air-quality.js`.

Register:

```js
{
  type: 'weather-air-quality',
  domain: 'weather.air_quality',
  defaultSize: { w: 4, h: 4 }
}
```

Display:
- current AQHI value and risk
- calculated/issued time
- forecast maximums for upcoming periods
- compact risk color treatment in CSS
- empty/error state for missing AQHI

Remember mobile and touch layout requirements from `AGENTS.md`.

## Docs

Update:
- `config.example.yaml`
- `docs/collector-network-requirements.md`
- `docs/cupola-spec.md`

## Tests

Backend:
- parser test with a saved Ontario summary fixture for Kitchener
- parser test for no matching location with useful error text
- parser test for unavailable/missing values
- station catalog cache test proving repeated province requests do not refetch
- AQHI auto-discovery test covering exact, containment, token-score, and low-confidence no-match cases
- collector fetch test with `httptest.Server` if URL construction is injectable

Frontend:
- widget render test for empty data
- current AQHI render
- forecast rows render

Verification commands:

```sh
go test ./internal/collector/envcanada/...
go test ./...
node --test test/frontend/*.test.js
```

## Main Risk

AQHI locations differ from Environment Canada weather stations. Reuse station retrieval/cache, but do not reuse nearest-station selection blindly. Auto-discovery should be province-scoped, confidence-scored, logged, and overrideable by explicit `air_quality_location`.
