package tiles

import (
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/protomaps/go-pmtiles/pmtiles"
)

// Handler serves map tiles from a local .pmtiles file.
// If the file is absent on first call to New, it is extracted from
// build.protomaps.com using the configured bounding box.
type Handler struct {
	server    *pmtiles.Server
	tileName  string // pmtiles filename without extension, e.g. "local"
	cachePath string // absolute path to the .pmtiles file, for direct serving
}

// New creates a tile Handler. If cachePath does not exist or is not a complete
// pmtiles file, it synchronously extracts a region from build.protomaps.com before returning — expect this
// to take a few minutes on first run. sourceKey is the remote filename
// (e.g. "20251215.pmtiles"); if empty, the latest available build is
// discovered automatically.
func New(ctx context.Context, cachePath string, lat, lon, radiusKM float64, sourceKey string) (*Handler, error) {
	reason, err := checkCache(cachePath)
	if err != nil {
		return nil, fmt.Errorf("tiles cache: %w", err)
	}
	if reason != "" {
		if sourceKey == "" {
			log.Printf("[tiles] discovering latest Protomaps build…")
			var err error
			sourceKey, err = findLatestSourceKey(ctx, protomapsURL, time.Now())
			if err != nil {
				return nil, fmt.Errorf("tiles discover: %w", err)
			}
		}
		log.Printf("[tiles] cache %s — extracting %s (this may take several minutes)...", reason, sourceKey)
		if err := extract(ctx, protomapsURL, cachePath, lat, lon, radiusKM, sourceKey); err != nil {
			return nil, fmt.Errorf("tiles extract: %w", err)
		}
		log.Printf("[tiles] extraction complete: %s", cachePath)
	} else {
		log.Printf("[tiles] using cached file: %s", cachePath)
	}

	absCachePath, err := filepath.Abs(cachePath)
	if err != nil {
		return nil, fmt.Errorf("tiles cache path: %w", err)
	}
	absDir := filepath.Dir(absCachePath)

	tileName := strings.TrimSuffix(filepath.Base(cachePath), ".pmtiles")
	logger := log.New(os.Stderr, "[tiles] ", 0)
	bucket := pmtiles.NewFileBucket(absDir)
	server, err := pmtiles.NewServerWithBucket(bucket, "", logger, 64, "")
	if err != nil {
		return nil, fmt.Errorf("tiles server: %w", err)
	}
	server.Start()

	return &Handler{server: server, tileName: tileName, cachePath: absCachePath}, nil
}

// checkCache returns why the file at path cannot be used as the tile cache, or
// "" if it can. It checks the header and size, not the tiles themselves: a
// partly extracted file has a blank header.
func checkCache(path string) (reason string, err error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "absent", nil
	}
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if info.Size() < pmtiles.HeaderV3LenBytes {
		return "incomplete", nil
	}
	buf := make([]byte, pmtiles.HeaderV3LenBytes)
	if _, err := io.ReadFull(f, buf); err != nil {
		return "", err
	}
	header, err := pmtiles.DeserializeHeader(buf)
	if err != nil {
		return "invalid", nil
	}
	if uint64(info.Size()) < header.TileDataOffset+header.TileDataLength {
		return "incomplete", nil
	}
	return "", nil
}

// ServeFile serves the raw .pmtiles file with HTTP range-request support,
// as required by the protomaps-leaflet browser client.
func (h *Handler) ServeFile(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, h.cachePath)
}

// ServeHTTP translates /tiles/{z}/{x}/{y} into /{tileName}/{z}/{x}/{y}.mvt
// and forwards to the pmtiles server.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Strip the /tiles prefix; path becomes /{z}/{x}/{y}
	suffix := strings.TrimPrefix(r.URL.Path, "/tiles")
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/" + h.tileName + suffix + ".mvt"
	h.server.ServeHTTP(w, r2)
}

const (
	protomapsURL = "https://build.protomaps.com"

	// buildLookbackDays is how far back to look for a build. Protomaps publishes
	// daily and keeps about the last week, so this leaves room for a gap.
	buildLookbackDays = 14
)

var probeClient = &http.Client{Timeout: 10 * time.Second}

// findLatestSourceKey probes baseURL for the most recent daily build, named
// YYYYMMDD.pmtiles, walking back one day at a time from now (in UTC).
func findLatestSourceKey(ctx context.Context, baseURL string, now time.Time) (string, error) {
	var lastErr error
	for i := range buildLookbackDays {
		key := now.UTC().AddDate(0, 0, -i).Format("20060102") + ".pmtiles"
		found, err := buildExists(ctx, baseURL+"/"+key)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if found {
			return key, nil
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr != nil {
		return "", fmt.Errorf("no Protomaps build found in the last %d days; set tiles.source_key in config to override (last error: %w)", buildLookbackDays, lastErr)
	}
	return "", fmt.Errorf("no Protomaps build found in the last %d days; set tiles.source_key in config to override", buildLookbackDays)
}

// buildExists reports whether url is available. A 404 is not an error.
func buildExists(ctx context.Context, url string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := probeClient.Do(req)
	if err != nil {
		return false, err
	}
	_ = resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("HEAD %s: %s", url, resp.Status)
	}
}

// extract downloads a pmtiles region from baseURL. It writes to a temporary
// file and renames it once complete, so an interrupted download is never
// mistaken for a valid cache on the next start.
func extract(ctx context.Context, baseURL, outputPath string, lat, lon, radiusKM float64, sourceKey string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create tile dir: %w", err)
	}
	bbox := boundingBox(lat, lon, radiusKM)
	logger := log.New(os.Stderr, "[tiles] ", 0)
	log.Printf("[tiles] bounding box: %s", bbox)

	partialPath := outputPath + ".partial"
	err := pmtiles.Extract(
		ctx,
		logger,
		baseURL,     // remote bucket
		sourceKey,   // e.g. "20251215.pmtiles"
		0,           // minzoom
		14,          // maxzoom
		"",          // region file (unused)
		bbox,        // "minlon,minlat,maxlon,maxlat"
		partialPath, // local output
		4,           // download threads
		0.1,         // overfetch fraction
		false,       // dry run
	)
	if err != nil {
		_ = os.Remove(partialPath)
		return err
	}
	return os.Rename(partialPath, outputPath)
}

// boundingBox returns a "minlon,minlat,maxlon,maxlat" string centred at
// (lat, lon) with the given radius in km.
func boundingBox(lat, lon, radiusKM float64) string {
	dLat := radiusKM / 111.0
	dLon := radiusKM / (111.0 * math.Cos(lat*math.Pi/180))
	return fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", lon-dLon, lat-dLat, lon+dLon, lat+dLat)
}
