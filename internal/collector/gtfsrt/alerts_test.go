package gtfsrt

import (
	"testing"
	"time"

	pb "github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
)

func period(start, end uint64) *pb.TimeRange {
	r := &pb.TimeRange{}
	if start > 0 {
		r.Start = &start
	}
	if end > 0 {
		r.End = &end
	}
	return r
}

// withActivePeriod sets the deprecated field that older feeds still send.
func withActivePeriod(a *pb.Alert) *pb.Alert {
	a.ActivePeriod = []*pb.TimeRange{period(100, 200)} //nolint:staticcheck
	return a
}

func TestAlertWindow(t *testing.T) {
	communication := []*pb.TimeRange{period(300, 400)}
	impact := []*pb.TimeRange{period(320, 380)}

	tests := []struct {
		name       string
		alert      *pb.Alert
		start, end int64 // 0 means nil
	}{
		{"no periods", &pb.Alert{}, 0, 0},
		{"legacy active_period only", withActivePeriod(&pb.Alert{}), 100, 200},
		{"communication_period over active_period", withActivePeriod(&pb.Alert{CommunicationPeriod: communication}), 300, 400},
		{"impact_period over all others", withActivePeriod(&pb.Alert{CommunicationPeriod: communication, ImpactPeriod: impact}), 320, 380},
		{"spans multiple periods", &pb.Alert{ImpactPeriod: []*pb.TimeRange{period(500, 600), period(100, 200)}}, 100, 600},
		{"open-ended", &pb.Alert{ImpactPeriod: []*pb.TimeRange{period(100, 0)}}, 100, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := alertWindow(tt.alert)
			check := func(field string, got *time.Time, want int64) {
				if want == 0 {
					if got != nil {
						t.Errorf("%s = %v, want nil", field, got)
					}
					return
				}
				if got == nil || got.Unix() != want {
					t.Errorf("%s = %v, want unix %d", field, got, want)
				}
			}
			check("start", start, tt.start)
			check("end", end, tt.end)
		})
	}
}
