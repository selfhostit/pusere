package geo

import (
	"math"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 12, 8, 0, 0, 0, time.UTC)

func at(minutes int, lat, lon float64) Point {
	return Point{Lat: lat, Lon: lon, At: t0.Add(time.Duration(minutes) * time.Minute)}
}

func TestDistance(t *testing.T) {
	// one degree of latitude is about 111.2 km
	if d := Distance(at(0, 0, 0), at(0, 1, 0)); math.Abs(d-111195) > 100 {
		t.Errorf("distance %.0f", d)
	}
}

func TestSimplifyKeepsCornersAndDropsPointsOnALine(t *testing.T) {
	track := []Point{at(0, 50, 4), at(1, 50.001, 4), at(2, 50.002, 4), at(3, 50.002, 4.003), at(4, 50.002, 4.006)}
	got := Simplify(track, 5)
	if len(got) != 3 || got[1] != track[2] {
		t.Errorf("simplified to %v", got)
	}
	if l := Length(track); math.Abs(l-Length(got)) > 1 {
		t.Errorf("length changed: %.1f vs %.1f", l, Length(got))
	}
}

func TestStaysFindsWhereSomeoneStayed(t *testing.T) {
	track := []Point{
		at(0, 50, 4), at(5, 50.0002, 4.0001), at(30, 50.0001, 4), // home for 30 minutes
		at(35, 50.01, 4.01),                        // on the way
		at(40, 50.02, 4.02), at(45, 50.0201, 4.02), // 5 minutes: too short
		at(50, 50.03, 4.03), at(120, 50.0301, 4.0301), // work
	}
	stays := Stays(track, 100, 10*time.Minute)
	if len(stays) != 2 {
		t.Fatalf("stays %v", stays)
	}
	if !stays[0].From.Equal(t0) || !stays[0].To.Equal(t0.Add(30*time.Minute)) || math.Abs(stays[1].Lat-50.03) > 0.001 {
		t.Errorf("stays %v", stays)
	}
}

func TestShortTracks(t *testing.T) {
	if len(Simplify(nil, 5)) != 0 || len(Stays(nil, 100, time.Minute)) != 0 || len(Stays([]Point{at(0, 1, 1)}, 100, time.Minute)) != 0 {
		t.Error("empty or one-point tracks")
	}
}
