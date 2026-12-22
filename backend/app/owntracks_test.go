package app_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/selfhostit/pusere/points"
)

const phoneToken = "a-token-only-the-phone-knows"

// addDevice saves a phone for user that signs in with phoneToken.
func addDevice(t testing.TB, a core.App, user *core.Record) *core.Record {
	t.Helper()
	col, err := a.FindCollectionByNameOrId("devices")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(phoneToken))
	d := core.NewRecord(col)
	d.Set("user", user.Id)
	d.Set("name", "Phone")
	d.Set("token_hash", hex.EncodeToString(sum[:]))
	if err := a.Save(d); err != nil {
		t.Fatal(err)
	}
	return d
}

func basicAuth(user, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
}

func savePoint(t testing.TB, a core.App, user string, at time.Time, lat, lon float64) {
	t.Helper()
	if _, err := points.Save(a, points.Point{User: user, At: at, Lat: lat, Lon: lon, Battery: -1, Source: points.SourceOwnTracks}); err != nil {
		t.Fatal(err)
	}
}

func countPoints(t testing.TB, a core.App, user string) int {
	t.Helper()
	recs, err := a.FindAllRecords(points.Collection, dbx.HashExp{"user": user})
	if err != nil {
		t.Fatal(err)
	}
	return len(recs)
}

const location = `{"_type":"location","lat":48.85837,"lon":2.294481,"tst":1766150400,"acc":12,"batt":81,"bs":2,"t":"p"}`

func TestOwnTracksStoresALocationAndAnswersWithThePartner(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	device := addDevice(t, a, me)
	savePoint(t, a, partner.Id, time.Unix(1766150000, 0), 50.5, 4.5)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/owntracks",
		Body:            strings.NewReader(location),
		Headers:         map[string]string{"Authorization": basicAuth(device.Id, phoneToken), "Content-Type": "application/json"},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"_type":"location"`, `"lat":50.5`, `"_type":"card"`, `"name":"sam"`, `"tid":"SA"`},
		// the phone's own position is not sent back to it
		NotExpectedContent: []string{`"lat":48.85837`},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 1 {
				t.Fatalf("%d points, want 1", n)
			}
			pos, err := app.FindFirstRecordByData(points.Positions, "user", me.Id)
			if err != nil {
				t.Fatal(err)
			}
			if pos.GetFloat("lat") != 48.85837 || pos.GetInt("battery") != 81 || !pos.GetBool("charging") {
				t.Errorf("position %v", pos.FieldsData())
			}
			d, _ := app.FindRecordById("devices", device.Id)
			if d.GetDateTime("last_seen").IsZero() || d.GetInt("battery") != 81 {
				t.Errorf("device %v", d.FieldsData())
			}
		},
	}
	s.Test(t)
}

func TestOwnTracksRejectsUnknownPhonesAndTokens(t *testing.T) {
	for name, auth := range map[string]string{
		"no auth":       "",
		"wrong token":   "token",
		"unknown phone": "phone",
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			me, _ := addUser(t, a, "alex@example.com", "owner")
			device := addDevice(t, a, me)
			headers := map[string]string{}
			switch auth {
			case "token":
				headers["Authorization"] = basicAuth(device.Id, "not-the-token")
			case "phone":
				headers["Authorization"] = basicAuth("nosuchdevice123", phoneToken)
			}
			s := tests.ApiScenario{
				Method:          http.MethodPost,
				URL:             "/api/app/owntracks",
				Body:            strings.NewReader(location),
				Headers:         headers,
				ExpectedStatus:  http.StatusUnauthorized,
				ExpectedContent: []string{`"status":401`},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
				AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
					if n := countPoints(t, app, me.Id); n != 0 {
						t.Errorf("%d points stored", n)
					}
				},
			}
			s.Test(t)
		})
	}
}

func TestOwnTracksSkipsALocationItAlreadyHas(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	device := addDevice(t, a, me)
	savePoint(t, a, me.Id, time.Unix(1766150400, 0), 48.85837, 2.294481)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/owntracks",
		Body:            strings.NewReader(location),
		Headers:         map[string]string{"Authorization": basicAuth(device.Id, phoneToken)},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`[]`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 1 {
				t.Errorf("%d points, want 1", n)
			}
		},
	}
	s.Test(t)
}

// A phone that lies still sends the same location again, with the time it was taken:
// that is contact, so the Now screen must not say it stopped reporting.
func TestARepeatedLocationCountsAsContact(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	device := addDevice(t, a, me)
	savePoint(t, a, me.Id, time.Unix(1766150400, 0), 48.85837, 2.294481)
	start := time.Now().Add(-time.Second)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/owntracks",
		Body:            strings.NewReader(location),
		Headers:         map[string]string{"Authorization": basicAuth(device.Id, phoneToken)},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`[]`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			pos, err := app.FindFirstRecordByData(points.Positions, "user", me.Id)
			if err != nil {
				t.Fatal(err)
			}
			if pos.GetDateTime("reported").Time().Before(start) {
				t.Errorf("reported %v, want now", pos.GetDateTime("reported"))
			}
			if at := pos.GetDateTime("at").Time().Unix(); at != 1766150400 {
				t.Errorf("the location's own time changed to %d", at)
			}
			if pos.GetInt("battery") != 81 || !pos.GetBool("charging") {
				t.Errorf("battery not updated: %v", pos.FieldsData())
			}
		},
	}
	s.Test(t)
}

func TestAQueuedLocationKeepsTheNewerBattery(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	savePoint(t, a, me.Id, time.Unix(2000, 0), 10, 10)
	if err := points.Reported(a, me.Id, time.Now(), time.Unix(2000, 0), 40, false); err != nil {
		t.Fatal(err)
	}
	if err := points.Reported(a, me.Id, time.Now(), time.Unix(1000, 0), 90, true); err != nil {
		t.Fatal(err)
	}
	pos, err := a.FindFirstRecordByData(points.Positions, "user", me.Id)
	if err != nil {
		t.Fatal(err)
	}
	if pos.GetInt("battery") != 40 || pos.GetBool("charging") {
		t.Errorf("battery from an older message: %v", pos.FieldsData())
	}
}

func TestOwnTracksIgnoresOtherMessages(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	device := addDevice(t, a, me)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/owntracks",
		Body:            strings.NewReader(`{"_type":"lwt","tst":1766150400}`),
		Headers:         map[string]string{"Authorization": basicAuth(device.Id, phoneToken)},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`[]`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 0 {
				t.Errorf("%d points stored", n)
			}
		},
	}
	s.Test(t)
}

func TestAnOldPointDoesNotMoveTheLivePosition(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	savePoint(t, a, me.Id, time.Unix(2000, 0), 10, 10)
	savePoint(t, a, me.Id, time.Unix(1000, 0), 20, 20) // arrived late from the phone's queue
	pos, err := a.FindFirstRecordByData(points.Positions, "user", me.Id)
	if err != nil {
		t.Fatal(err)
	}
	if pos.GetFloat("lat") != 10 {
		t.Errorf("live position moved to the older point: %v", pos.FieldsData())
	}
	if n := countPoints(t, a, me.Id); n != 2 {
		t.Errorf("%d points, want 2", n)
	}
}

func TestPointsAreOnlyTheirOwners(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	_, partnerToken := addUser(t, a, "sam@example.com", "member")
	savePoint(t, a, me.Id, time.Unix(1766150400, 0), 48.85837, 2.294481)

	s := tests.ApiScenario{
		Method:             http.MethodGet,
		URL:                "/api/collections/points/records",
		Headers:            map[string]string{"Authorization": partnerToken},
		ExpectedStatus:     http.StatusOK,
		ExpectedContent:    []string{`"totalItems":0`},
		NotExpectedContent: []string{`48.85837`},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestPeopleSeeEachOthersLivePosition(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	_, partnerToken := addUser(t, a, "sam@example.com", "member")
	savePoint(t, a, me.Id, time.Unix(1766150400, 0), 48.85837, 2.294481)

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/collections/positions/records",
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"totalItems":1`, `48.85837`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestNobodyWritesPointsThroughTheAPI(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/collections/points/records",
		Body:            strings.NewReader(`{"user":"` + me.Id + `","at":"2026-12-19 10:00:00.000Z","lat":1,"lon":1,"source":"web"}`),
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusForbidden,
		ExpectedContent: []string{`"status":403`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestAddingAPhoneGivesItsSetupOnceAndHidesTheToken(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	s := tests.ApiScenario{
		Method:         http.MethodPost,
		URL:            "/api/app/devices",
		Body:           strings.NewReader(`{"name":"Pixel"}`),
		Headers:        map[string]string{"Authorization": token, "Content-Type": "application/json"},
		ExpectedStatus: http.StatusOK,
		ExpectedContent: []string{`"name":"Pixel"`, `"token":"`, `"link":"owntracks:///config?inline=`,
			`/api/app/owntracks"`, `"mode":3`},
		TestAppFactory: func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			devices, err := app.FindAllRecords("devices", dbx.HashExp{"user": me.Id})
			if err != nil || len(devices) != 1 {
				t.Fatalf("%d devices, err %v", len(devices), err)
			}
			if len(devices[0].GetString("token_hash")) != 64 {
				t.Error("token is not stored as a sha256 hash")
			}
		},
	}
	s.Test(t)
}

func TestPhonesListWithoutTheirToken(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	addDevice(t, a, me)
	sum := sha256.Sum256([]byte(phoneToken))
	s := tests.ApiScenario{
		Method:             http.MethodGet,
		URL:                "/api/collections/devices/records",
		Headers:            map[string]string{"Authorization": token},
		ExpectedStatus:     http.StatusOK,
		ExpectedContent:    []string{`"totalItems":1`, `"name":"Phone"`},
		NotExpectedContent: []string{`token_hash`, hex.EncodeToString(sum[:])},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}
