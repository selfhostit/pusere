package app_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/selfhostit/pusere/points"
)

// addAsk saves an ask from one person to another.
func addAsk(t testing.TB, a core.App, from, to *core.Record, status string, expires time.Time) *core.Record {
	t.Helper()
	col, err := a.FindCollectionByNameOrId("asks")
	if err != nil {
		t.Fatal(err)
	}
	ask := core.NewRecord(col)
	ask.Set("from", from.Id)
	ask.Set("to", to.Id)
	ask.Set("status", status)
	ask.Set("expires", expires)
	if err := a.Save(ask); err != nil {
		t.Fatal(err)
	}
	return ask
}

func asksFrom(t testing.TB, a core.App, from *core.Record) []*core.Record {
	t.Helper()
	recs, err := a.FindAllRecords("asks", dbx.HashExp{"from": from.Id})
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func TestAskOpensOneAsk(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/asks",
		Body:            strings.NewReader(`{"to":"` + partner.Id + `"}`),
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"open"`, `"to":"` + partner.Id + `"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := len(asksFrom(t, app, me)); n != 1 {
				t.Errorf("%d asks, want 1", n)
			}
		},
	}
	s.Test(t)
}

func TestAskingAgainReturnsTheOpenAsk(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	open := addAsk(t, a, me, partner, "open", time.Now().Add(10*time.Minute))

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/asks",
		Body:            strings.NewReader(`{"to":"` + partner.Id + `"}`),
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"id":"` + open.Id + `"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := len(asksFrom(t, app, me)); n != 1 {
				t.Errorf("%d asks, want 1", n)
			}
		},
	}
	s.Test(t)
}

func TestAnUnansweredAskExpires(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	old := addAsk(t, a, me, partner, "open", time.Now().Add(-time.Minute))

	s := tests.ApiScenario{
		Method:             http.MethodPost,
		URL:                "/api/app/asks",
		Body:               strings.NewReader(`{"to":"` + partner.Id + `"}`),
		Headers:            map[string]string{"Authorization": token},
		ExpectedStatus:     http.StatusOK,
		ExpectedContent:    []string{`"status":"open"`},
		NotExpectedContent: []string{`"id":"` + old.Id + `"`},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			rec, _ := app.FindRecordById("asks", old.Id)
			if rec.GetString("status") != "expired" {
				t.Errorf("old ask is %q, want expired", rec.GetString("status"))
			}
		},
	}
	s.Test(t)
}

func TestYouCantAskYourself(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/asks",
		Body:            strings.NewReader(`{"to":"` + me.Id + `"}`),
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusBadRequest,
		ExpectedContent: []string{`"status":400`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestSharingAnswersTheAskWithOneLocation(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, partnerToken := addUser(t, a, "sam@example.com", "member")
	ask := addAsk(t, a, me, partner, "open", time.Now().Add(10*time.Minute))

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/asks/" + ask.Id + "/answer",
		Body:            strings.NewReader(`{"share":true,"lat":50.5,"lon":4.5,"accuracy":8}`),
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"shared"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			recs, err := app.FindAllRecords(points.Collection, dbx.HashExp{"user": partner.Id})
			if err != nil || len(recs) != 1 || recs[0].GetString("source") != "ask" {
				t.Fatalf("points %v, %v", recs, err)
			}
			rec, _ := app.FindRecordById("asks", ask.Id)
			if rec.GetString("point") != recs[0].Id || rec.GetDateTime("answered_at").IsZero() {
				t.Errorf("ask %v", rec.FieldsData())
			}
			pos, err := app.FindFirstRecordByData(points.Positions, "user", partner.Id)
			if err != nil || pos.GetFloat("lat") != 50.5 {
				t.Errorf("position %v, %v", pos, err)
			}
		},
	}
	s.Test(t)
}

func TestNotNowSharesNothing(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, partnerToken := addUser(t, a, "sam@example.com", "member")
	ask := addAsk(t, a, me, partner, "open", time.Now().Add(10*time.Minute))

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/asks/" + ask.Id + "/answer",
		Body:            strings.NewReader(`{"share":false,"lat":50.5,"lon":4.5,"accuracy":8}`),
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"declined"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, partner.Id); n != 0 {
				t.Errorf("%d points stored", n)
			}
		},
	}
	s.Test(t)
}

func TestOnlyTheAskedPersonAnswersAnOpenAsk(t *testing.T) {
	for name, tc := range map[string]struct {
		status, answerer string
		expires          time.Duration
		want             int
	}{
		"the asker":    {"open", "me", 10 * time.Minute, http.StatusNotFound},
		"someone else": {"open", "other", 10 * time.Minute, http.StatusNotFound},
		"expired":      {"open", "partner", -time.Minute, http.StatusConflict},
		"answered":     {"declined", "partner", 10 * time.Minute, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			me, myToken := addUser(t, a, "alex@example.com", "owner")
			partner, partnerToken := addUser(t, a, "sam@example.com", "member")
			_, otherToken := addUser(t, a, "kim@example.com", "member")
			ask := addAsk(t, a, me, partner, tc.status, time.Now().Add(tc.expires))
			token := map[string]string{"me": myToken, "partner": partnerToken, "other": otherToken}[tc.answerer]

			s := tests.ApiScenario{
				Method:          http.MethodPost,
				URL:             "/api/app/asks/" + ask.Id + "/answer",
				Body:            strings.NewReader(`{"share":true,"lat":50.5,"lon":4.5,"accuracy":8}`),
				Headers:         map[string]string{"Authorization": token},
				ExpectedStatus:  tc.want,
				ExpectedContent: []string{`"status":`},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
				AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
					if n := countPoints(t, app, partner.Id); n != 0 {
						t.Errorf("%d points stored", n)
					}
				},
			}
			s.Test(t)
		})
	}
}

func TestOnlyThePeopleInAnAskSeeIt(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	_, otherToken := addUser(t, a, "kim@example.com", "member")
	addAsk(t, a, me, partner, "open", time.Now().Add(10*time.Minute))

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/collections/asks/records",
		Headers:         map[string]string{"Authorization": otherToken},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"totalItems":0`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}
