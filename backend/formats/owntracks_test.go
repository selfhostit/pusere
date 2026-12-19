package formats

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The files in testdata/owntracks are messages recorded from OwnTracks for
// Android in HTTP mode, with the position moved.
func readMessage(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "owntracks", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseOwnTracksLocation(t *testing.T) {
	loc, ok, err := ParseOwnTracks(readMessage(t, "location.json"))
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	want := OwnTracksLocation{
		Lat: 48.85837, Lon: 2.294481, At: time.Unix(1766150400, 0).UTC(),
		Accuracy: 12, Altitude: 35, Speed: 4, Course: 270,
		Battery: 81, Charging: false, Trigger: "p",
	}
	if loc != want {
		t.Errorf("got %+v\nwant %+v", loc, want)
	}
}

func TestParseOwnTracksChargingAndMissingBattery(t *testing.T) {
	loc, ok, err := ParseOwnTracks([]byte(`{"_type":"location","lat":1,"lon":2,"tst":1700000000,"bs":2}`))
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if !loc.Charging || loc.Battery != -1 {
		t.Errorf("charging=%v battery=%d", loc.Charging, loc.Battery)
	}
}

func TestParseOwnTracksIgnoresOtherMessages(t *testing.T) {
	for _, body := range [][]byte{readMessage(t, "lwt.json"), readMessage(t, "transition.json"), []byte(""), []byte("  \n")} {
		if _, ok, err := ParseOwnTracks(body); ok || err != nil {
			t.Errorf("%q: ok=%v err=%v", body, ok, err)
		}
	}
}

func TestParseOwnTracksRejectsBadLocations(t *testing.T) {
	for _, body := range []string{
		`{"_type":"location","lon":2,"tst":1700000000}`,
		`{"_type":"location","lat":1,"lon":2}`,
		`{"_type":"location","lat":91,"lon":2,"tst":1700000000}`,
		`{"_type":"location","lat":1,"lon":-181,"tst":1700000000}`,
	} {
		if _, ok, err := ParseOwnTracks([]byte(body)); ok || !errors.Is(err, ErrInvalidLocation) {
			t.Errorf("%s: ok=%v err=%v", body, ok, err)
		}
	}
	if _, _, err := ParseOwnTracks([]byte("{not json")); err == nil {
		t.Error("broken JSON was accepted")
	}
}

func TestOwnTracksReply(t *testing.T) {
	reply := OwnTracksReply([]OwnTracksFriend{{
		ID: "abc", Name: "Sam Lee", Lat: 1.5, Lon: 2.5, At: time.Unix(1700000000, 0), Accuracy: 9.7, Battery: -1,
	}})
	b, _ := json.Marshal(reply)
	got := string(b)
	for _, want := range []string{`"_type":"location"`, `"topic":"owntracks/pusere/abc"`, `"tid":"SL"`,
		`"lat":1.5`, `"tst":1700000000`, `"_type":"card"`, `"name":"Sam Lee"`} {
		if !strings.Contains(got, want) {
			t.Errorf("reply %s has no %s", got, want)
		}
	}
	if strings.Contains(got, "batt") {
		t.Errorf("unknown battery was sent: %s", got)
	}
	if b, _ := json.Marshal(OwnTracksReply(nil)); string(b) != "[]" {
		t.Errorf("no friends: %s", b)
	}
}

func TestOwnTracksConfigLink(t *testing.T) {
	cfg := OwnTracksConfig("https://pusere.example.ts.net/api/app/owntracks", "dev1", "s3cret+/=", "alex")
	link, err := OwnTracksConfigLink(cfg)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "owntracks:///config?inline="
	if !strings.HasPrefix(link, prefix) {
		t.Fatalf("link %s", link)
	}
	inline, err := url.QueryUnescape(strings.TrimPrefix(link, prefix))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(inline)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back["_type"] != "configuration" || back["mode"] != 3.0 || back["username"] != "dev1" ||
		back["password"] != "s3cret+/=" || back["tid"] != "AL" {
		t.Errorf("config %v", back)
	}
}

func TestTrackerID(t *testing.T) {
	for name, want := range map[string]string{
		"Sam Lee": "SL", "alex": "AL", "jo.van-dam": "JV", "Ö": "Ö", "": "??", "Anna Maria Lopez": "AM",
	} {
		if got := TrackerID(name); got != want {
			t.Errorf("TrackerID(%q) = %q, want %q", name, got, want)
		}
	}
}
