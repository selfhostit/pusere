package app_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/selfhostit/pusere/points"
)

// pause pauses a person until the given time.
func pause(t testing.TB, a core.App, u *core.Record, until time.Time, recording bool) {
	t.Helper()
	u.Set("paused_until", until)
	u.Set("pause_recording", !recording)
	if err := a.Save(u); err != nil {
		t.Fatal(err)
	}
}

// The privacy table in docs/plan.md, one test per row that isn't tested elsewhere.

func TestPartnersSeeLivePositionsUnlessPaused(t *testing.T) {
	for name, tc := range map[string]struct {
		until time.Duration
		want  string
	}{
		"sharing":       {0, `"totalItems":1`},
		"paused":        {time.Hour, `"totalItems":0`},
		"pause is over": {-time.Hour, `"totalItems":1`},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			me, _ := addUser(t, a, "alex@example.com", "owner")
			_, partnerToken := addUser(t, a, "sam@example.com", "member")
			savePoint(t, a, me.Id, time.Unix(1766150400, 0), 50.5, 4.5)
			if tc.until != 0 {
				pause(t, a, me, time.Now().Add(tc.until), true)
			}
			s := tests.ApiScenario{
				Method:          http.MethodGet,
				URL:             "/api/collections/positions/records",
				Headers:         map[string]string{"Authorization": partnerToken},
				ExpectedStatus:  http.StatusOK,
				ExpectedContent: []string{tc.want},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
			}
			s.Test(t)
		})
	}
}

func TestYouSeeYourOwnPositionWhilePaused(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	savePoint(t, a, me.Id, time.Unix(1766150400, 0), 50.5, 4.5)
	pause(t, a, me, time.Now().Add(time.Hour), true)

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/collections/positions/records",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"totalItems":1`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestOwnTracksDoesNotShowAPausedPartner(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	device := addDevice(t, a, me)
	savePoint(t, a, partner.Id, time.Unix(1766150000, 0), 50.5, 4.5)
	pause(t, a, partner, time.Now().Add(time.Hour), true)

	s := tests.ApiScenario{
		Method:             http.MethodPost,
		URL:                "/api/app/owntracks",
		Body:               strings.NewReader(location),
		Headers:            map[string]string{"Authorization": basicAuth(device.Id, phoneToken)},
		ExpectedStatus:     http.StatusOK,
		ExpectedContent:    []string{`[]`},
		NotExpectedContent: []string{`"lat":50.5`},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestPauseRecordingDropsThePhonesPoints(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	device := addDevice(t, a, me)
	pause(t, a, me, time.Now().Add(time.Hour), false)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/owntracks",
		Body:            strings.NewReader(location),
		Headers:         map[string]string{"Authorization": basicAuth(device.Id, phoneToken)},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`[]`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 0 {
				t.Errorf("%d points kept while recording is paused", n)
			}
		},
	}
	s.Test(t)
}

func TestTheOwnerCantChangeSomeoneElsesPrivacy(t *testing.T) {
	for _, field := range []string{`"paused_until":"2099-01-01 00:00:00.000Z"`, `"pause_recording":true`, `"keep_days":30`} {
		t.Run(field, func(t *testing.T) {
			a := newApp(t)
			_, ownerToken := addUser(t, a, "alex@example.com", "owner")
			partner, _ := addUser(t, a, "sam@example.com", "member")
			s := tests.ApiScenario{
				Method:          http.MethodPatch,
				URL:             "/api/collections/users/records/" + partner.Id,
				Body:            strings.NewReader(`{` + field + `}`),
				Headers:         map[string]string{"Authorization": ownerToken, "Content-Type": "application/json"},
				ExpectedStatus:  http.StatusNotFound,
				ExpectedContent: []string{`"status":404`},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
			}
			s.Test(t)
		})
	}
}

func TestYouCanPauseYourself(t *testing.T) {
	a := newApp(t)
	addUser(t, a, "alex@example.com", "owner")
	partner, token := addUser(t, a, "sam@example.com", "member")
	s := tests.ApiScenario{
		Method:          http.MethodPatch,
		URL:             "/api/collections/users/records/" + partner.Id,
		Body:            strings.NewReader(`{"paused_until":"2099-01-01 00:00:00.000Z","pause_recording":true,"keep_days":30}`),
		Headers:         map[string]string{"Authorization": token, "Content-Type": "application/json"},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"keep_days":30`, `"pause_recording":true`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestDeletingARangeOnlyDeletesYourOwnPoints(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	day := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	savePoint(t, a, me.Id, day.Add(-time.Hour), 10, 10) // the day before: kept
	savePoint(t, a, me.Id, day.Add(8*time.Hour), 20, 20)
	savePoint(t, a, me.Id, day.Add(20*time.Hour), 30, 30)
	savePoint(t, a, partner.Id, day.Add(9*time.Hour), 40, 40)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/points/delete",
		Body:            strings.NewReader(`{"from":"2026-12-12T00:00:00Z","to":"2026-12-13T00:00:00Z"}`),
		Headers:         map[string]string{"Authorization": token, "Content-Type": "application/json"},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"deleted":2`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 1 {
				t.Errorf("%d of my points left, want 1", n)
			}
			if n := countPoints(t, app, partner.Id); n != 1 {
				t.Errorf("%d of the partner's points left, want 1", n)
			}
			pos, err := app.FindFirstRecordByData(points.Positions, "user", me.Id)
			if err != nil || pos.GetFloat("lat") != 10 {
				t.Errorf("live position %v, %v; want back on the day before", pos, err)
			}
		},
	}
	s.Test(t)
}
