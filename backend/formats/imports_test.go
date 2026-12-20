package formats

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readFile(t *testing.T, data []byte) (string, []Point, []Visit, error) {
	t.Helper()
	var points []Point
	var visits []Visit
	format, err := ReadImport(bytes.NewReader(data), int64(len(data)), func(it Item) error {
		if it.Point != nil {
			points = append(points, *it.Point)
		}
		if it.Visit != nil {
			visits = append(visits, *it.Visit)
		}
		return nil
	})
	return format, points, visits, err
}

func readTestdata(t *testing.T, name string) (string, []Point, []Visit) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "google", name))
	if err != nil {
		t.Fatal(err)
	}
	format, points, visits, err := readFile(t, data)
	if err != nil {
		t.Fatal(err)
	}
	return format, points, visits
}

func TestGooglePhoneExport(t *testing.T) {
	format, points, visits := readTestdata(t, "Timeline.json")
	if format != GooglePhone {
		t.Errorf("format %q", format)
	}
	// activity start and end, two path points, one raw signal
	if len(points) != 5 || len(visits) != 1 {
		t.Fatalf("%d points, %d visits", len(points), len(visits))
	}
	v := visits[0]
	if v.Name != "Home" || v.Lat != 50.1 || !v.From.Equal(time.Date(2024, 3, 2, 7, 0, 0, 0, time.UTC)) {
		t.Errorf("visit %+v", v)
	}
	raw := points[4]
	if raw.Accuracy != 13 || raw.Altitude != 31.5 || raw.Speed != 36 || raw.Source != "google" || raw.Battery != -1 {
		t.Errorf("raw signal %+v", raw)
	}
	if p := points[2]; p.Lat != 50.12 || !p.At.Equal(time.Date(2024, 3, 2, 9, 10, 0, 0, time.UTC)) {
		t.Errorf("path point %+v", p)
	}
}

func TestGoogleIPhoneExport(t *testing.T) {
	format, points, visits := readTestdata(t, "ios.json")
	if format != GoogleIOS || len(points) != 4 || len(visits) != 1 {
		t.Fatalf("%q: %d points, %d visits", format, len(points), len(visits))
	}
	if visits[0].Name != "Work" || visits[0].Lon != 4.2 {
		t.Errorf("visit %+v", visits[0])
	}
	if p := points[2]; p.Lat != 50.12 || !p.At.Equal(time.Date(2024, 3, 2, 9, 10, 0, 0, time.UTC)) {
		t.Errorf("path point %+v", p)
	}
}

func TestGoogleRecords(t *testing.T) {
	format, points, visits := readTestdata(t, "Records.json")
	if format != GoogleRecords || len(points) != 2 || len(visits) != 0 {
		t.Fatalf("%q: %d points, %d visits", format, len(points), len(visits))
	}
	p := points[0]
	if p.Lat != 50.1 || p.Lon != 4.2 || p.Accuracy != 20 || p.Speed != 18 || p.Course != 90 {
		t.Errorf("record %+v", p)
	}
	if !points[1].At.Equal(time.UnixMilli(1551510060000)) {
		t.Errorf("timestampMs read as %v", points[1].At)
	}
}

func TestGoogleSemanticHistory(t *testing.T) {
	format, points, visits := readTestdata(t, "2019_MARCH.json")
	if format != GoogleSemantic || len(points) != 3 || len(visits) != 1 {
		t.Fatalf("%q: %d points, %d visits", format, len(points), len(visits))
	}
	if v := visits[0]; v.Name != "The Bakery" || v.Address == "" || v.To.Sub(v.From) != 30*time.Minute {
		t.Errorf("visit %+v", v)
	}
	if p := points[1]; p.Lat != 50.13 || p.Accuracy != 10 {
		t.Errorf("raw path point %+v", p)
	}
}

func TestAZipOfMonthlyFiles(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range []string{"2019_MARCH.json", "Records.json"} {
		data, _ := os.ReadFile(filepath.Join("testdata", "google", name))
		f, _ := z.Create("Takeout/Location History/" + name)
		f.Write(data)
	}
	f, _ := z.Create("Takeout/Location History/Settings.json")
	f.Write([]byte(`{"createdTime":"2019-01-01T00:00:00Z"}`))
	z.Close()

	format, points, visits, err := readFile(t, buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if format != GoogleSemantic || len(points) != 5 || len(visits) != 1 {
		t.Errorf("%q: %d points, %d visits", format, len(points), len(visits))
	}
}

func TestAPusereExportImportsAgain(t *testing.T) {
	var geojson bytes.Buffer
	w, _ := NewWriter("geojson", &geojson, "")
	w.Begin()
	for _, p := range exportPoints {
		w.Point(p)
	}
	w.End()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, _ := z.Create("points.geojson")
	f.Write(geojson.Bytes())
	f, _ = z.Create("places.json")
	f.Write([]byte(`[{"name":"Home","lat":50,"lon":4,"radius":100}]`))
	z.Close()

	format, points, _, err := readFile(t, buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if format != Pusere || len(points) != 2 {
		t.Fatalf("%q: %d points", format, len(points))
	}
	p := points[0]
	if p.Lat != 50.5 || p.Lon != 4.25 || p.Accuracy != 12 || p.Battery != 80 || p.Source != "owntracks" || !p.At.Equal(exportPoints[0].At) {
		t.Errorf("point %+v", p)
	}
	if points[1].Battery != -1 {
		t.Errorf("unknown battery read as %d", points[1].Battery)
	}
}

func TestOtherFilesAreRefused(t *testing.T) {
	for name, data := range map[string]string{
		"text":       "hello",
		"other json": `{"hello":"world"}`,
		"a list":     `[{"name":"Home"}]`,
	} {
		if _, _, _, err := readFile(t, []byte(data)); !errors.Is(err, ErrUnknownFile) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParseLatLng(t *testing.T) {
	for in, want := range map[string][2]float64{
		"50.8798°, 4.7005°":   {50.8798, 4.7005},
		"geo:50.8798,4.7005":  {50.8798, 4.7005},
		"-33.8688°,151.2093°": {-33.8688, 151.2093},
	} {
		lat, lon, ok := parseLatLng(in)
		if !ok || lat != want[0] || lon != want[1] {
			t.Errorf("%q: %v %v %v", in, lat, lon, ok)
		}
	}
	if _, _, ok := parseLatLng("nowhere"); ok {
		t.Error("parsed nowhere")
	}
}

func TestE7Overflow(t *testing.T) {
	if got := e7(4294967296 - 337000000); got != -33.7 {
		t.Errorf("e7 overflow: %v", got)
	}
}
