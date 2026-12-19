// Package formats reads and writes the location formats Pusere speaks. It has no
// database code: callers turn what it reads into points (see backend/points).
package formats

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode"
)

// OwnTracksLocation is the part of an OwnTracks "location" message that Pusere keeps.
type OwnTracksLocation struct {
	Lat, Lon float64
	At       time.Time
	Accuracy float64 // meters, 0 when not sent
	Altitude float64 // meters
	Speed    float64 // km/h
	Course   float64 // degrees
	Battery  int     // percent, -1 when not sent
	Charging bool
	Trigger  string // why the phone sent it (p ping, u manual, r reportLocation, ...)
}

// ErrInvalidLocation is returned for a location message without a usable position or time.
var ErrInvalidLocation = errors.New("invalid OwnTracks location")

type ownTracksMessage struct {
	Type string   `json:"_type"`
	Lat  *float64 `json:"lat"`
	Lon  *float64 `json:"lon"`
	Tst  int64    `json:"tst"`
	Acc  float64  `json:"acc"`
	Alt  float64  `json:"alt"`
	Vel  float64  `json:"vel"`
	Cog  float64  `json:"cog"`
	Batt *int     `json:"batt"`
	Bs   int      `json:"bs"`
	T    string   `json:"t"`
}

// ParseOwnTracks reads one message that OwnTracks posted in HTTP mode. ok is false
// for anything that isn't a location (Pusere ignores those), including an empty body.
func ParseOwnTracks(body []byte) (loc OwnTracksLocation, ok bool, err error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return loc, false, nil
	}
	var m ownTracksMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return loc, false, err
	}
	if m.Type != "location" {
		return loc, false, nil
	}
	if m.Lat == nil || m.Lon == nil || m.Tst <= 0 ||
		*m.Lat < -90 || *m.Lat > 90 || *m.Lon < -180 || *m.Lon > 180 {
		return loc, false, ErrInvalidLocation
	}
	loc = OwnTracksLocation{
		Lat: *m.Lat, Lon: *m.Lon,
		At:       time.Unix(m.Tst, 0).UTC(),
		Accuracy: m.Acc, Altitude: m.Alt, Speed: m.Vel, Course: m.Cog,
		Battery:  -1,
		Charging: m.Bs == 2 || m.Bs == 3, // charging or full, so plugged in
		Trigger:  m.T,
	}
	if m.Batt != nil {
		loc.Battery = *m.Batt
	}
	return loc, true, nil
}

// OwnTracksFriend is someone else's latest position, sent back to OwnTracks so its
// own map shows them too.
type OwnTracksFriend struct {
	ID, Name string
	Lat, Lon float64
	At       time.Time
	Accuracy float64
	Battery  int // -1 when unknown
}

// OwnTracksReply is the body Pusere answers a post with: a location and a card
// (the name to show) for each friend.
func OwnTracksReply(friends []OwnTracksFriend) []map[string]any {
	reply := []map[string]any{}
	for _, f := range friends {
		topic := "owntracks/pusere/" + f.ID
		loc := map[string]any{
			"_type": "location", "topic": topic, "tid": TrackerID(f.Name),
			"lat": f.Lat, "lon": f.Lon, "tst": f.At.Unix(), "acc": int(f.Accuracy),
		}
		if f.Battery >= 0 {
			loc["batt"] = f.Battery
		}
		reply = append(reply, loc, map[string]any{
			"_type": "card", "topic": topic, "tid": TrackerID(f.Name), "name": f.Name,
		})
	}
	return reply
}

// OwnTracksConfig is the configuration a phone imports to report to Pusere in
// HTTP mode, signing in with its device id and token.
func OwnTracksConfig(endpoint, deviceID, token, name string) map[string]any {
	return map[string]any{
		"_type":      "configuration",
		"mode":       3, // HTTP
		"url":        endpoint,
		"auth":       true,
		"username":   deviceID,
		"password":   token,
		"deviceId":   "phone",
		"tid":        TrackerID(name),
		"monitoring": 1, // significant changes: light on the battery
	}
}

// OwnTracksConfigLink is the owntracks:///config link (or QR code) that loads a
// configuration into the app.
func OwnTracksConfigLink(config map[string]any) (string, error) {
	b, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	return "owntracks:///config?inline=" + url.QueryEscape(base64.StdEncoding.EncodeToString(b)), nil
}

// TrackerID is the two-letter label OwnTracks shows on the map: the initials of
// the name, or its first two letters.
func TrackerID(name string) string {
	var letters []rune
	for _, word := range strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		letters = append(letters, []rune(word)[0])
	}
	if len(letters) < 2 {
		letters = []rune(strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return r
			}
			return -1
		}, name))
	}
	if len(letters) > 2 {
		letters = letters[:2]
	}
	if len(letters) == 0 {
		return "??"
	}
	return strings.ToUpper(string(letters))
}
