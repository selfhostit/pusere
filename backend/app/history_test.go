package app_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

// a day with a stay at home (08:00 to 08:30), a walk, and a point the next day
func saveDay(t testing.TB, a core.App, user string) {
	t.Helper()
	day := time.Date(2026, 12, 12, 8, 0, 0, 0, time.UTC)
	savePoint(t, a, user, day, 50.0, 4.0)
	savePoint(t, a, user, day.Add(15*time.Minute), 50.0002, 4.0001)
	savePoint(t, a, user, day.Add(30*time.Minute), 50.0001, 4.0)
	savePoint(t, a, user, day.Add(40*time.Minute), 50.01, 4.01)
	savePoint(t, a, user, day.Add(24*time.Hour), 51.0, 5.0)
}

func addDayShare(t testing.TB, a core.App, owner, viewer *core.Record, status string, expires time.Time) *core.Record {
	t.Helper()
	col, err := a.FindCollectionByNameOrId("day_shares")
	if err != nil {
		t.Fatal(err)
	}
	s := core.NewRecord(col)
	s.Set("owner", owner.Id)
	s.Set("viewer", viewer.Id)
	s.Set("day", "2026-12-12")
	s.Set("tz", "UTC")
	s.Set("status", status)
	s.Set("expires", expires)
	if err := a.Save(s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTrackShowsYourDayWithItsStays(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	saveDay(t, a, me.Id)

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/app/track?day=2026-12-12&tz=UTC",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"day":"2026-12-12"`, `"stays":[{"lat":50.000`, `"from":"2026-12-12T08:00:00Z","to":"2026-12-12T08:30:00Z"`, `[4.01,50.01,`},
		// the next day isn't in it
		NotExpectedContent: []string{`[5,51,`},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestTrackFollowsTheTimeZone(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	saveDay(t, a, me.Id)

	// 08:00 to 08:40 UTC on 12 December is still 11 December in Honolulu (UTC-10)
	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/app/track?day=2026-12-11&tz=Pacific/Honolulu",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`[4.01,50.01,`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestOthersSeeOnlyTheDaysYouShared(t *testing.T) {
	for name, tc := range map[string]struct {
		status string
		want   int
	}{
		"not asked":  {"", http.StatusForbidden},
		"asked":      {"open", http.StatusForbidden},
		"declined":   {"declined", http.StatusForbidden},
		"shared":     {"shared", http.StatusOK},
		"taken back": {"revoked", http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			me, _ := addUser(t, a, "alex@example.com", "owner")
			partner, partnerToken := addUser(t, a, "sam@example.com", "member")
			saveDay(t, a, me.Id)
			if tc.status != "" {
				addDayShare(t, a, me, partner, tc.status, time.Now().Add(time.Hour))
			}
			s := tests.ApiScenario{
				Method:          http.MethodGet,
				URL:             "/api/app/track?day=2026-12-12&user=" + me.Id,
				Headers:         map[string]string{"Authorization": partnerToken},
				ExpectedStatus:  tc.want,
				ExpectedContent: []string{`"`},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
			}
			s.Test(t)
		})
	}
}

func TestASharedDayDoesNotOpenTheNextOne(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, partnerToken := addUser(t, a, "sam@example.com", "member")
	saveDay(t, a, me.Id)
	addDayShare(t, a, me, partner, "shared", time.Now().Add(time.Hour))

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/app/track?day=2026-12-13&user=" + me.Id,
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusForbidden,
		ExpectedContent: []string{`"status":403`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestAskingForADayOpensOneAsk(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, partnerToken := addUser(t, a, "sam@example.com", "member")
	open := addDayShare(t, a, me, partner, "open", time.Now().Add(time.Hour))

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/day-shares",
		Body:            strings.NewReader(`{"owner":"` + me.Id + `","day":"2026-12-12"}`),
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"id":"` + open.Id + `"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestAskingForANewDay(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	_, partnerToken := addUser(t, a, "sam@example.com", "member")

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/day-shares",
		Body:            strings.NewReader(`{"owner":"` + me.Id + `","day":"2026-12-12"}`),
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"open"`, `"day":"2026-12-12"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestOnlyTheOwnerSharesADay(t *testing.T) {
	for name, tc := range map[string]struct {
		as   string
		want int
		body string
	}{
		"owner":  {"owner", http.StatusOK, `"status":"shared"`},
		"viewer": {"viewer", http.StatusNotFound, `"status":404`},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			me, myToken := addUser(t, a, "alex@example.com", "owner")
			partner, partnerToken := addUser(t, a, "sam@example.com", "member")
			share := addDayShare(t, a, me, partner, "open", time.Now().Add(time.Hour))
			token := map[string]string{"owner": myToken, "viewer": partnerToken}[tc.as]
			s := tests.ApiScenario{
				Method:          http.MethodPost,
				URL:             "/api/app/day-shares/" + share.Id + "/answer",
				Body:            strings.NewReader(`{"share":true,"tz":"Europe/Brussels"}`),
				Headers:         map[string]string{"Authorization": token},
				ExpectedStatus:  tc.want,
				ExpectedContent: []string{tc.body},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
			}
			s.Test(t)
		})
	}
}

func TestTakingADayBack(t *testing.T) {
	a := newApp(t)
	me, myToken := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	share := addDayShare(t, a, me, partner, "shared", time.Now().Add(time.Hour))

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/day-shares/" + share.Id + "/revoke",
		Headers:         map[string]string{"Authorization": myToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"revoked"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestOnlyThePeopleInADayShareSeeIt(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	_, otherToken := addUser(t, a, "kim@example.com", "member")
	addDayShare(t, a, me, partner, "shared", time.Now().Add(time.Hour))

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/collections/day_shares/records",
		Headers:         map[string]string{"Authorization": otherToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"totalItems":0`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}
