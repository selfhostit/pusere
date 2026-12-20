package formats

import (
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"time"
)

// Point is one stored location, as exports write it and imports read it.
type Point struct {
	At       time.Time `json:"at"`
	Lat      float64   `json:"-"`
	Lon      float64   `json:"-"`
	Accuracy float64   `json:"accuracy,omitempty"` // meters
	Altitude float64   `json:"altitude,omitempty"` // meters
	Speed    float64   `json:"speed,omitempty"`    // km/h
	Course   float64   `json:"course,omitempty"`   // degrees
	Battery  int       `json:"battery,omitempty"`  // percent; 0 or less: unknown
	Source   string    `json:"source,omitempty"`
}

// Writer writes points one at a time, so an export of years of history never has
// to be in memory: Begin, then Point for each, oldest first, then End.
type Writer interface {
	Begin() error
	Point(p Point) error
	End() error
}

// NewWriter returns the writer for a format: "gpx", "geojson" or "csv". The name
// goes in the file where the format has one (GPX).
func NewWriter(format string, w io.Writer, name string) (Writer, error) {
	switch format {
	case "gpx":
		return &gpxWriter{w: w, name: name}, nil
	case "geojson":
		return &geoJSONWriter{w: w}, nil
	case "csv":
		return &csvWriter{w: csv.NewWriter(w)}, nil
	}
	return nil, fmt.Errorf("unknown format %q", format)
}

// ContentType is the media type of a format's files.
func ContentType(format string) string {
	switch format {
	case "gpx":
		return "application/gpx+xml"
	case "geojson":
		return "application/geo+json"
	case "csv":
		return "text/csv; charset=utf-8"
	}
	return "application/octet-stream"
}

// GPX 1.1: one track, one segment, for any map or GIS tool.
type gpxWriter struct {
	w    io.Writer
	name string
}

func (g *gpxWriter) Begin() error {
	_, err := io.WriteString(g.w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+
		`<gpx version="1.1" creator="Pusere" xmlns="http://www.topografix.com/GPX/1/1">`+"\n<trk><name>")
	if err == nil {
		err = xml.EscapeText(g.w, []byte(g.name))
	}
	if err == nil {
		_, err = io.WriteString(g.w, "</name><trkseg>\n")
	}
	return err
}

func (g *gpxWriter) Point(p Point) error {
	ele := ""
	if p.Altitude != 0 {
		ele = "<ele>" + num(p.Altitude) + "</ele>"
	}
	_, err := fmt.Fprintf(g.w, `<trkpt lat="%s" lon="%s">%s<time>%s</time></trkpt>`+"\n",
		num(p.Lat), num(p.Lon), ele, p.At.UTC().Format(time.RFC3339))
	return err
}

func (g *gpxWriter) End() error {
	_, err := io.WriteString(g.w, "</trkseg></trk>\n</gpx>\n")
	return err
}

// GeoJSON: a FeatureCollection of points, with the other fields as properties.
// This is Pusere's own format, which Pusere imports again.
type geoJSONWriter struct {
	w     io.Writer
	first bool
}

func (g *geoJSONWriter) Begin() error {
	g.first = true
	_, err := io.WriteString(g.w, `{"type":"FeatureCollection","features":[`+"\n")
	return err
}

func (g *geoJSONWriter) Point(p Point) error {
	props, err := json.Marshal(p)
	if err != nil {
		return err
	}
	sep := ",\n"
	if g.first {
		sep, g.first = "", false
	}
	_, err = fmt.Fprintf(g.w, `%s{"type":"Feature","geometry":{"type":"Point","coordinates":[%s,%s]},"properties":%s}`,
		sep, num(p.Lon), num(p.Lat), props)
	return err
}

func (g *geoJSONWriter) End() error {
	_, err := io.WriteString(g.w, "\n]}\n")
	return err
}

// CSV, for a spreadsheet.
type csvWriter struct {
	w *csv.Writer
}

func (c *csvWriter) Begin() error {
	return c.w.Write([]string{"time", "lat", "lon", "accuracy_m", "altitude_m", "speed_kmh", "course_deg", "battery_pct", "source"})
}

func (c *csvWriter) Point(p Point) error {
	battery := ""
	if p.Battery > 0 {
		battery = strconv.Itoa(p.Battery)
	}
	return c.w.Write([]string{p.At.UTC().Format(time.RFC3339), num(p.Lat), num(p.Lon),
		num(p.Accuracy), num(p.Altitude), num(p.Speed), num(p.Course), battery, p.Source})
}

func (c *csvWriter) End() error {
	c.w.Flush()
	return c.w.Error()
}

func num(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
