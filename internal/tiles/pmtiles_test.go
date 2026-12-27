package tiles

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// buildServer answers 200 for the given build dates and status for all others.
func buildServer(t *testing.T, status int, dates ...string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, d := range dates {
			if r.URL.Path == "/"+d+".pmtiles" {
				return
			}
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestFindLatestSourceKey(t *testing.T) {
	utc := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	// Still the evening of the 26th here, but already the 27th in UTC.
	eastern := time.Date(2026, 12, 26, 22, 0, 0, 0, time.FixedZone("EST", -5*60*60))

	tests := []struct {
		name   string
		now    time.Time
		status int
		dates  []string
		want   string
	}{
		{"newest of the retained week", utc, 404, []string{"20261221", "20261226", "20261227"}, "20261227"},
		{"today not published yet", utc, 404, []string{"20261225", "20261226"}, "20261226"},
		{"crosses month and year", time.Date(2027, 1, 2, 1, 0, 0, 0, time.UTC), 404, []string{"20261230"}, "20261230"},
		{"uses UTC dates", eastern, 404, []string{"20261226", "20261227"}, "20261227"},
		{"oldest day in the window", utc, 404, []string{"20261214"}, "20261214"},
		{"continues past server errors", utc, 503, []string{"20261225"}, "20261225"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := buildServer(t, tt.status, tt.dates...)
			got, err := findLatestSourceKey(context.Background(), srv.URL, tt.now)
			if err != nil {
				t.Fatal(err)
			}
			if want := tt.want + ".pmtiles"; got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestFindLatestSourceKeyErrors(t *testing.T) {
	for status, want := range map[int]string{
		http.StatusNotFound:           "tiles.source_key",
		http.StatusServiceUnavailable: "503",
	} {
		srv := buildServer(t, status)
		_, err := findLatestSourceKey(context.Background(), srv.URL, time.Now())
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("status %d: got error %v, want one containing %q", status, err, want)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := findLatestSourceKey(ctx, "http://127.0.0.1:0", time.Now()); err != context.Canceled {
		t.Errorf("cancelled: got %v, want context.Canceled", err)
	}
}

func TestExtractFailureLeavesNoCache(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "local.pmtiles")
	srv := buildServer(t, http.StatusNotFound)
	if err := extract(context.Background(), srv.URL, out, 43.5, -80.5, 1, "20261227.pmtiles"); err == nil {
		t.Fatal("expected an error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("files left behind: %v", entries)
	}
}
