package formats

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// Visit is a stay an imported file names, like Google's visits.
type Visit struct {
	Lat, Lon float64
	From, To time.Time
	Name     string
	Address  string
}

// Item is one thing read from an imported file: a point or a visit.
type Item struct {
	Point *Point
	Visit *Visit
}

// ErrUnknownFile is returned for a file that isn't a format Pusere imports.
var ErrUnknownFile = errors.New("not a Google Timeline or Pusere file")

// The formats ReadImport recognises.
const (
	GooglePhone    = "google-phone"    // Timeline.json exported from Google Maps on Android
	GoogleIOS      = "google-ios"      // the same export from an iPhone
	GoogleRecords  = "google-records"  // Takeout's Records.json (raw points)
	GoogleSemantic = "google-semantic" // Takeout's monthly Semantic Location History files
	Pusere         = "pusere"          // points.geojson from a Pusere export
)

// ReadImport reads a Google Timeline export (any of its formats) or a Pusere
// export, a single JSON file or a zip of them, and calls fn for each point and
// visit in it. It streams: memory stays flat however big the file is. It returns
// the format it found.
func ReadImport(r io.ReaderAt, size int64, fn func(Item) error) (string, error) {
	head := make([]byte, 4)
	if _, err := r.ReadAt(head, 0); err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if string(head) == "PK\x03\x04" {
		return readZip(r, size, fn)
	}
	return readJSON(io.NewSectionReader(r, 0, size), fn)
}

func readZip(r io.ReaderAt, size int64, fn func(Item) error) (string, error) {
	z, err := zip.NewReader(r, size)
	if err != nil {
		return "", ErrUnknownFile
	}
	format := ""
	for _, f := range z.File {
		name := strings.ToLower(f.Name)
		if !strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".geojson") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		found, err := readJSON(rc, fn)
		rc.Close()
		if errors.Is(err, ErrUnknownFile) {
			continue // Takeout's other files, a Pusere export's places
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", f.Name, err)
		}
		if format == "" {
			format = found
		}
	}
	if format == "" {
		return "", ErrUnknownFile
	}
	return format, nil
}

func readJSON(r io.Reader, fn func(Item) error) (string, error) {
	dec := json.NewDecoder(bufio.NewReaderSize(r, 64<<10))
	tok, err := dec.Token()
	if err != nil {
		return "", ErrUnknownFile
	}
	if tok == json.Delim('[') {
		return readIOS(dec, fn)
	}
	if tok != json.Delim('{') {
		return "", ErrUnknownFile
	}
	format := ""
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		key, _ := tok.(string)
		switch key {
		case "semanticSegments":
			format = GooglePhone
			err = eachElement(dec, func() error {
				var s phoneSegment
				if err := dec.Decode(&s); err != nil {
					return err
				}
				return s.items(fn)
			})
		case "rawSignals":
			format = GooglePhone
			err = eachElement(dec, func() error {
				var s rawSignal
				if err := dec.Decode(&s); err != nil {
					return err
				}
				return s.items(fn)
			})
		case "locations":
			format = GoogleRecords
			err = eachElement(dec, func() error {
				var l record
				if err := dec.Decode(&l); err != nil {
					return err
				}
				return l.items(fn)
			})
		case "timelineObjects":
			format = GoogleSemantic
			err = eachElement(dec, func() error {
				var o timelineObject
				if err := dec.Decode(&o); err != nil {
					return err
				}
				return o.items(fn)
			})
		case "features":
			format = Pusere
			err = eachElement(dec, func() error {
				var f feature
				if err := dec.Decode(&f); err != nil {
					return err
				}
				return f.items(fn)
			})
		default:
			var skip json.RawMessage
			err = dec.Decode(&skip)
		}
		if err != nil {
			return "", err
		}
	}
	if format == "" {
		return "", ErrUnknownFile
	}
	return format, nil
}

// eachElement calls each once per element of the JSON array that comes next.
func eachElement(dec *json.Decoder, each func() error) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim('[') {
		return errors.New("expected a list")
	}
	for dec.More() {
		if err := each(); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

func point(lat, lon float64, at time.Time, source string) *Point {
	return &Point{At: at.UTC(), Lat: lat, Lon: lon, Battery: -1, Source: source}
}

// Android's Timeline.json

type latLng struct {
	LatLng string `json:"latLng"`
}

type phoneSegment struct {
	StartTime    string `json:"startTime"`
	EndTime      string `json:"endTime"`
	TimelinePath []struct {
		Point string `json:"point"`
		Time  string `json:"time"`
	} `json:"timelinePath"`
	Visit *struct {
		TopCandidate struct {
			SemanticType  string `json:"semanticType"`
			PlaceLocation latLng `json:"placeLocation"`
		} `json:"topCandidate"`
	} `json:"visit"`
	Activity *struct {
		Start latLng `json:"start"`
		End   latLng `json:"end"`
	} `json:"activity"`
}

func (s phoneSegment) items(fn func(Item) error) error {
	start, okStart := parseTime(s.StartTime, "")
	end, okEnd := parseTime(s.EndTime, "")
	for _, p := range s.TimelinePath {
		lat, lon, ok := parseLatLng(p.Point)
		at, okAt := parseTime(p.Time, "")
		if ok && okAt {
			if err := fn(Item{Point: point(lat, lon, at, "google")}); err != nil {
				return err
			}
		}
	}
	if s.Visit != nil && okStart && okEnd {
		if lat, lon, ok := parseLatLng(s.Visit.TopCandidate.PlaceLocation.LatLng); ok {
			v := &Visit{Lat: lat, Lon: lon, From: start.UTC(), To: end.UTC(), Name: semanticName(s.Visit.TopCandidate.SemanticType)}
			if err := fn(Item{Visit: v}); err != nil {
				return err
			}
		}
	}
	if s.Activity != nil {
		return activityEnds(s.Activity.Start.LatLng, s.Activity.End.LatLng, start, okStart, end, okEnd, fn)
	}
	return nil
}

func activityEnds(from, to string, start time.Time, okStart bool, end time.Time, okEnd bool, fn func(Item) error) error {
	if lat, lon, ok := parseLatLng(from); ok && okStart {
		if err := fn(Item{Point: point(lat, lon, start, "google")}); err != nil {
			return err
		}
	}
	if lat, lon, ok := parseLatLng(to); ok && okEnd {
		return fn(Item{Point: point(lat, lon, end, "google")})
	}
	return nil
}

type rawSignal struct {
	Position *struct {
		LatLng    string  `json:"LatLng"`
		Accuracy  float64 `json:"accuracyMeters"`
		Altitude  float64 `json:"altitudeMeters"`
		Speed     float64 `json:"speedMetersPerSecond"`
		Timestamp string  `json:"timestamp"`
	} `json:"position"`
}

func (s rawSignal) items(fn func(Item) error) error {
	if s.Position == nil {
		return nil // wifi scans and activity guesses
	}
	lat, lon, ok := parseLatLng(s.Position.LatLng)
	at, okAt := parseTime(s.Position.Timestamp, "")
	if !ok || !okAt {
		return nil
	}
	p := point(lat, lon, at, "google")
	p.Accuracy, p.Altitude, p.Speed = s.Position.Accuracy, s.Position.Altitude, s.Position.Speed*3.6
	return fn(Item{Point: p})
}

// the iPhone's export: a list of segments, places as "geo:lat,lon"

type iosSegment struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Visit     *struct {
		TopCandidate struct {
			SemanticType  string `json:"semanticType"`
			PlaceLocation string `json:"placeLocation"`
		} `json:"topCandidate"`
	} `json:"visit"`
	Activity *struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"activity"`
	TimelinePath []struct {
		Point  string `json:"point"`
		Offset string `json:"durationMinutesOffsetFromStartTime"`
	} `json:"timelinePath"`
}

func readIOS(dec *json.Decoder, fn func(Item) error) (string, error) {
	seen := 0
	for dec.More() {
		var s iosSegment
		if err := dec.Decode(&s); err != nil {
			return "", ErrUnknownFile
		}
		start, okStart := parseTime(s.StartTime, "")
		if !okStart {
			continue
		}
		seen++
		end, okEnd := parseTime(s.EndTime, "")
		for _, p := range s.TimelinePath {
			lat, lon, ok := parseLatLng(p.Point)
			minutes, err := strconv.ParseFloat(p.Offset, 64)
			if ok && err == nil {
				at := start.Add(time.Duration(minutes * float64(time.Minute)))
				if err := fn(Item{Point: point(lat, lon, at, "google")}); err != nil {
					return "", err
				}
			}
		}
		if s.Visit != nil && okEnd {
			if lat, lon, ok := parseLatLng(s.Visit.TopCandidate.PlaceLocation); ok {
				v := &Visit{Lat: lat, Lon: lon, From: start.UTC(), To: end.UTC(), Name: semanticName(s.Visit.TopCandidate.SemanticType)}
				if err := fn(Item{Visit: v}); err != nil {
					return "", err
				}
			}
		}
		if s.Activity != nil {
			if err := activityEnds(s.Activity.Start, s.Activity.End, start, okStart, end, okEnd, fn); err != nil {
				return "", err
			}
		}
	}
	if _, err := dec.Token(); err != nil {
		return "", err
	}
	if seen == 0 {
		return "", ErrUnknownFile
	}
	return GoogleIOS, nil
}

// Takeout's Records.json

type record struct {
	LatE7       *int64  `json:"latitudeE7"`
	LonE7       *int64  `json:"longitudeE7"`
	Accuracy    float64 `json:"accuracy"`
	Altitude    float64 `json:"altitude"`
	Velocity    float64 `json:"velocity"` // m/s
	Heading     float64 `json:"heading"`
	Timestamp   string  `json:"timestamp"`
	TimestampMs string  `json:"timestampMs"`
}

func (r record) items(fn func(Item) error) error {
	at, ok := parseTime(r.Timestamp, r.TimestampMs)
	if r.LatE7 == nil || r.LonE7 == nil || !ok {
		return nil
	}
	p := point(e7(*r.LatE7), e7(*r.LonE7), at, "google")
	p.Accuracy, p.Altitude, p.Speed, p.Course = r.Accuracy, r.Altitude, r.Velocity*3.6, r.Heading
	return fn(Item{Point: p})
}

// e7 turns Google's degrees times 10^7 into degrees. Some old records overflowed
// a 32-bit number; those are put back.
func e7(v int64) float64 {
	if v > 1800000000 {
		v -= 4294967296
	}
	return float64(v) / 1e7
}

// Takeout's Semantic Location History (2022_APRIL.json and so on)

type location struct {
	LatE7       *int64  `json:"latitudeE7"`
	LonE7       *int64  `json:"longitudeE7"`
	LatE7Short  *int64  `json:"latE7"`
	LngE7Short  *int64  `json:"lngE7"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	Accuracy    float64 `json:"accuracyMeters"`
	Timestamp   string  `json:"timestamp"`
	TimestampMs string  `json:"timestampMs"`
}

func (l location) latLon() (float64, float64, bool) {
	lat, lon := l.LatE7, l.LonE7
	if lat == nil || lon == nil {
		lat, lon = l.LatE7Short, l.LngE7Short
	}
	if lat == nil || lon == nil {
		return 0, 0, false
	}
	return e7(*lat), e7(*lon), true
}

type duration struct {
	StartTimestamp   string `json:"startTimestamp"`
	EndTimestamp     string `json:"endTimestamp"`
	StartTimestampMs string `json:"startTimestampMs"`
	EndTimestampMs   string `json:"endTimestampMs"`
}

type timelineObject struct {
	PlaceVisit *struct {
		Location location `json:"location"`
		Duration duration `json:"duration"`
	} `json:"placeVisit"`
	ActivitySegment *struct {
		StartLocation     location `json:"startLocation"`
		EndLocation       location `json:"endLocation"`
		Duration          duration `json:"duration"`
		SimplifiedRawPath struct {
			Points []location `json:"points"`
		} `json:"simplifiedRawPath"`
	} `json:"activitySegment"`
}

func (o timelineObject) items(fn func(Item) error) error {
	if v := o.PlaceVisit; v != nil {
		lat, lon, ok := v.Location.latLon()
		from, okFrom := parseTime(v.Duration.StartTimestamp, v.Duration.StartTimestampMs)
		to, okTo := parseTime(v.Duration.EndTimestamp, v.Duration.EndTimestampMs)
		if ok && okFrom && okTo {
			visit := &Visit{Lat: lat, Lon: lon, From: from.UTC(), To: to.UTC(), Name: v.Location.Name, Address: v.Location.Address}
			if err := fn(Item{Visit: visit}); err != nil {
				return err
			}
		}
	}
	if a := o.ActivitySegment; a != nil {
		start, okStart := parseTime(a.Duration.StartTimestamp, a.Duration.StartTimestampMs)
		end, okEnd := parseTime(a.Duration.EndTimestamp, a.Duration.EndTimestampMs)
		if lat, lon, ok := a.StartLocation.latLon(); ok && okStart {
			if err := fn(Item{Point: point(lat, lon, start, "google")}); err != nil {
				return err
			}
		}
		for _, l := range a.SimplifiedRawPath.Points {
			lat, lon, ok := l.latLon()
			at, okAt := parseTime(l.Timestamp, l.TimestampMs)
			if ok && okAt {
				p := point(lat, lon, at, "google")
				p.Accuracy = l.Accuracy
				if err := fn(Item{Point: p}); err != nil {
					return err
				}
			}
		}
		if lat, lon, ok := a.EndLocation.latLon(); ok && okEnd {
			return fn(Item{Point: point(lat, lon, end, "google")})
		}
	}
	return nil
}

// Pusere's own points.geojson

type feature struct {
	Geometry struct {
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
	Properties Point `json:"properties"`
}

func (f feature) items(fn func(Item) error) error {
	if len(f.Geometry.Coordinates) < 2 || f.Properties.At.IsZero() {
		return nil
	}
	p := f.Properties
	p.Lon, p.Lat, p.At = f.Geometry.Coordinates[0], f.Geometry.Coordinates[1], p.At.UTC()
	if p.Battery <= 0 {
		p.Battery = -1
	}
	if p.Source == "" {
		p.Source = "pusere"
	}
	return fn(Item{Point: &p})
}

// parseTime reads an ISO time, or milliseconds since 1970.
func parseTime(iso, ms string) (time.Time, bool) {
	if iso != "" {
		t, err := time.Parse(time.RFC3339Nano, iso)
		return t, err == nil
	}
	if ms != "" {
		n, err := strconv.ParseInt(ms, 10, 64)
		return time.UnixMilli(n), err == nil
	}
	return time.Time{}, false
}

// parseLatLng reads "50.8798°, 4.7005°" (Android) or "geo:50.8798,4.7005" (iPhone).
func parseLatLng(s string) (float64, float64, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "geo:")
	s = strings.ReplaceAll(s, "°", "")
	lat, lon, ok := strings.Cut(s, ",")
	if !ok {
		return 0, 0, false
	}
	la, err1 := strconv.ParseFloat(strings.TrimSpace(lat), 64)
	lo, err2 := strconv.ParseFloat(strings.TrimSpace(lon), 64)
	if err1 != nil || err2 != nil || math.Abs(la) > 90 || math.Abs(lo) > 180 {
		return 0, 0, false
	}
	return la, lo, true
}

// semanticName names Google's guesses at a place: HOME is "Home", others none.
func semanticName(t string) string {
	switch strings.ToUpper(t) {
	case "HOME", "INFERRED_HOME":
		return "Home"
	case "WORK", "INFERRED_WORK":
		return "Work"
	}
	return ""
}
