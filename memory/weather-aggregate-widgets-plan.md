# Weather Aggregate Widgets Plan

## Goal

Introduce two dense overlay weather-related widgets:

- `weather-current-aggregate`: combines current weather, current air quality, and current solar activity.
- `weather-forecast-aggregate`: combines weather forecast, air quality forecast, and solar forecast.

Both widgets should gracefully fall back when one or more collectors/domains are missing, rendering whatever data is available.

## Existing Fit

Cupola already supports multi-domain frontend widgets through `def.domains`, currently used by the `alerts` widget. The grid fetches initial state for each domain, keeps a partial `stateMap`, registers SSE subscriptions per domain, and calls `render`/`onUpdate` with the map.

This means the aggregate widgets can be implemented as frontend-only widgets plus profile import metadata. No new backend aggregate collector or domain type is required.

## Widget Definitions

Add:

- `cmd/cupola/frontend/js/widgets/weather-current-aggregate.js`
- `cmd/cupola/frontend/js/widgets/weather-forecast-aggregate.js`

Register:

```js
window.CupolaWidgets.push({
  type: 'weather-current-aggregate',
  domains: ['weather.current', 'weather.air_quality', 'solar.weather.current'],
  defaultSize: { w: 6, h: 4 },
  subscriptionParams: () => null,
  render(container, stateMap, config) { render(container, stateMap, config); },
  onUpdate(container, stateMap, config) { render(container, stateMap, config); },
});
```

```js
window.CupolaWidgets.push({
  type: 'weather-forecast-aggregate',
  domains: ['weather.forecast', 'weather.air_quality', 'solar.weather.forecast'],
  defaultSize: { w: 8, h: 7 },
  subscriptionParams: () => null,
  render(container, stateMap, config) { render(container, stateMap, config); },
  onUpdate(container, stateMap, config) { render(container, stateMap, config); },
});
```

The widget picker already treats multi-domain widgets as available when any declared domain is active, which matches the fallback requirement.

## Current Aggregate Rendering

Read:

- `stateMap['weather.current']`
- `stateMap['weather.air_quality']`
- `stateMap['solar.weather.current']`

Layout:

- Make current weather the primary visual: temperature, condition, feels-like, humidity, wind, pressure, UV.
- Render AQHI as a compact metric block: value, risk, location, and small risk bar.
- Render solar activity as a compact metric block: Kp, description, aurora status, optional flare.

Fallback:

- If weather is missing, omit the main weather block and let AQHI/solar occupy the card.
- If AQHI is missing, omit the AQHI block.
- If solar is missing, omit the solar block.
- If all are missing, render the standard unavailable state.

## Forecast Aggregate Rendering

Read:

- `stateMap['weather.forecast']`
- `stateMap['weather.air_quality']`
- `stateMap['solar.weather.forecast']`

Layout:

- Make weather forecast the primary list.
- Include compact AQHI forecast values either:
  - inline per weather period when labels line up clearly, or
  - as a compact AQHI strip if label matching is too brittle.
- Include solar forecast as a compact Kp strip/list, since solar periods are shorter and do not map cleanly to weather day/night periods.

Fallback:

- If weather forecast is missing, still show AQHI and/or solar forecasts.
- If AQHI forecast is missing, omit AQHI forecast section.
- If solar forecast is missing, omit solar forecast section.
- If all are missing, render the standard unavailable state.

## Shared Helpers

Consider a small shared browser global, for example:

- `cmd/cupola/frontend/js/widgets/weather-shared.js`

Candidate helpers:

- `esc`
- `bearingToCompass`
- `uvRisk`
- `aqhiColor`
- `fmtAQHIValue`
- `kpColor`
- `fmtTime`

Keep this scoped. If refactoring existing widgets makes the change larger than useful, duplicate minimal helper logic in the new files and defer shared cleanup.

## Asset Registration

Update:

- `cmd/cupola/frontend/index.html`
  - include the two new widget scripts, and optionally `weather-shared.js` before weather/solar widgets if introduced.
- `cmd/cupola/frontend/sw.js`
  - add the new files to the PWA precache list.

## Profile Import Metadata

Update `internal/api/profiles.go`:

```go
"weather-current-aggregate": {
    Domains: []domain.DomainType{
        domain.DomainWeatherCurrent,
        domain.DomainWeatherAirQuality,
        domain.DomainSolarWeatherCurrent,
    },
},
"weather-forecast-aggregate": {
    Domains: []domain.DomainType{
        domain.DomainWeatherForecast,
        domain.DomainWeatherAirQuality,
        domain.DomainSolarWeatherForecast,
    },
},
```

The import validation may report missing domains if not all are present. That is acceptable for visibility, but importing should remain possible when at least one required domain exists, matching existing multi-domain behavior.

## CSS

Add focused CSS blocks to `cmd/cupola/frontend/css/main.css`.

Requirements:

- Dense but scannable.
- Stable dimensions with `min-height: 0`, controlled overflow, and no text overlap.
- Works at phone, tablet, and desktop widths.
- Avoid nested cards; use unframed sections/metrics inside the widget.
- Preserve existing weather/solar visual language without making the widget monochrome.

## Tests

Add frontend tests:

- `test/frontend/weather-current-aggregate.test.js`
- `test/frontend/weather-forecast-aggregate.test.js`

Coverage:

- widget registration has expected `type`, `domains`, and `defaultSize`.
- current aggregate renders all three sources.
- current aggregate renders with only weather.
- current aggregate renders with only AQHI.
- current aggregate renders with only solar.
- forecast aggregate renders all three forecast sources.
- forecast aggregate renders useful output with missing AQHI or solar.
- all user/source text is escaped.

Update backend profile import tests if needed so the new widget types are recognized.

## Verification

Run:

```sh
node --test test/frontend/*.test.js
go test ./...
```

Then manually inspect responsive behavior at phone, tablet, and desktop widths because these widgets are intentionally dense and therefore prone to overflow issues.
