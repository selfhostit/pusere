package formats

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

var exportPoints = []Point{
	{At: time.Date(2026, 12, 12, 8, 0, 0, 0, time.UTC), Lat: 50.5, Lon: 4.25, Accuracy: 12, Battery: 80, Source: "owntracks"},
	{At: time.Date(2026, 12, 12, 8, 5, 0, 0, time.UTC), Lat: 50.51, Lon: 4.26, Altitude: 30, Source: "ask"},
}

func write(t *testing.T, format string) string {
	t.Helper()
	var buf bytes.Buffer
	w, err := NewWriter(format, &buf, "Alex & Sam")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Begin(); err != nil {
		t.Fatal(err)
	}
	for _, p := range exportPoints {
		if err := w.Point(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.End(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestGPX(t *testing.T) {
	out := write(t, "gpx")
	var doc struct {
		Name   string `xml:"trk>name"`
		Points []struct {
			Lat  float64 `xml:"lat,attr"`
			Time string  `xml:"time"`
		} `xml:"trk>trkseg>trkpt"`
	}
	if err := xml.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if doc.Name != "Alex & Sam" || len(doc.Points) != 2 || doc.Points[1].Lat != 50.51 || doc.Points[0].Time != "2026-12-12T08:00:00Z" {
		t.Errorf("%+v", doc)
	}
	if !strings.Contains(out, "<ele>30</ele>") {
		t.Errorf("no altitude in\n%s", out)
	}
}

func TestGeoJSON(t *testing.T) {
	out := write(t, "geojson")
	var doc struct {
		Features []struct {
			Geometry struct {
				Coordinates []float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties map[string]any `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	f := doc.Features[0]
	if len(doc.Features) != 2 || f.Geometry.Coordinates[0] != 4.25 || f.Properties["source"] != "owntracks" || f.Properties["at"] != "2026-12-12T08:00:00Z" {
		t.Errorf("%+v", doc)
	}
}

func TestCSV(t *testing.T) {
	out := write(t, "csv")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[1] != "2026-12-12T08:00:00Z,50.5,4.25,12,0,0,0,80,owntracks" {
		t.Errorf("%q", lines)
	}
}

func TestUnknownFormat(t *testing.T) {
	if _, err := NewWriter("kml", &bytes.Buffer{}, ""); err == nil {
		t.Error("no error for an unknown format")
	}
}
