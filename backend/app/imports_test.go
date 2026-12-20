package app_test

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/selfhostit/pusere/points"
)

var googleSample = filepath.Join("..", "formats", "testdata", "google", "Timeline.json")

// waitForImport waits until the import's status is want, or fails.
func waitForImport(t testing.TB, a core.App, id, want string) *core.Record {
	t.Helper()
	for range 100 {
		rec, err := a.FindRecordById("imports", id)
		if err == nil && rec.GetString("status") == want {
			return rec
		}
		time.Sleep(50 * time.Millisecond)
	}
	rec, _ := a.FindRecordById("imports", id)
	t.Fatalf("import never got to %q: %v", want, rec)
	return nil
}

func lastImport(t testing.TB, a core.App, user string) *core.Record {
	t.Helper()
	recs, err := a.FindAllRecords("imports", dbx.HashExp{"user": user})
	if err != nil || len(recs) != 1 {
		t.Fatalf("imports %v, %v", recs, err)
	}
	return recs[0]
}

// addImport saves an import in a status, with the sample file uploaded.
func addImport(t testing.TB, a core.App, user *core.Record, status string) *core.Record {
	t.Helper()
	col, err := a.FindCollectionByNameOrId("imports")
	if err != nil {
		t.Fatal(err)
	}
	rec := core.NewRecord(col)
	rec.Set("user", user.Id)
	rec.Set("status", status)
	rec.Set("points", 5)
	rec.Set("visits", 1)
	if err := a.Save(rec); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(googleSample)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(a.DataDir(), "imports")
	os.MkdirAll(dir, 0o700)
	if err := os.WriteFile(filepath.Join(dir, rec.Id), data, 0o600); err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestUploadingShowsWhatsInTheFile(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	data, err := os.ReadFile(googleSample)
	if err != nil {
		t.Fatal(err)
	}

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/imports",
		Body:            bytes.NewReader(data),
		Headers:         map[string]string{"Authorization": token, "X-File-Name": "Timeline.json"},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"reading"`, `"file_name":"Timeline.json"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			rec := waitForImport(t, app, lastImport(t, app, me.Id).Id, "preview")
			if rec.GetString("format") != "google-phone" || rec.GetInt("points") != 5 || rec.GetInt("visits") != 1 {
				t.Errorf("preview %v", rec.FieldsData())
			}
			if rec.GetDateTime("first").IsZero() || rec.GetDateTime("last").IsZero() {
				t.Errorf("no first and last time: %v", rec.FieldsData())
			}
			if n := countPoints(t, app, me.Id); n != 0 {
				t.Errorf("%d points saved before confirming", n)
			}
		},
	}
	s.Test(t)
}

func TestUploadingAnotherFileFails(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/imports",
		Body:            bytes.NewReader([]byte(`{"hello":"world"}`)),
		Headers:         map[string]string{"Authorization": token, "X-File-Name": "hello.json"},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"reading"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			rec := waitForImport(t, app, lastImport(t, app, me.Id).Id, "failed")
			if rec.GetString("error") != "This isn't a Google Timeline export or a Pusere export." {
				t.Errorf("error %q", rec.GetString("error"))
			}
		},
	}
	s.Test(t)
}

func TestConfirmingImportsPointsAndVisits(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	rec := addImport(t, a, me, "preview")
	// a point the file also has is not stored twice
	savePoint(t, a, me.Id, time.Date(2024, 3, 2, 9, 10, 0, 0, time.UTC), 50.12, 4.22)

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/imports/" + rec.Id + "/confirm",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"running"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			done := waitForImport(t, app, rec.Id, "done")
			if done.GetInt("added_points") != 4 || done.GetInt("added_visits") != 1 || done.GetInt("progress") != 100 {
				t.Errorf("import %v", done.FieldsData())
			}
			if n := countPoints(t, app, me.Id); n != 5 {
				t.Errorf("%d points, want 5", n)
			}
			stays, err := app.FindAllRecords("stays", dbx.HashExp{"user": me.Id})
			if err != nil || len(stays) != 1 || stays[0].GetString("name") != "Home" {
				t.Errorf("stays %v, %v", stays, err)
			}
			if _, err := os.Stat(filepath.Join(app.DataDir(), "imports", rec.Id)); !os.IsNotExist(err) {
				t.Errorf("the uploaded file is still there: %v", err)
			}
		},
	}
	s.Test(t)
}

func TestUndoDeletesExactlyWhatTheImportAdded(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	rec := addImport(t, a, me, "done")
	savePoint(t, a, me.Id, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), 10, 10) // from the phone
	if _, err := points.SaveBatch(a, []points.Point{
		{User: me.Id, At: time.Date(2020, 1, 1, 9, 0, 0, 0, time.UTC), Lat: 20, Lon: 20, Battery: -1, Source: points.SourceGoogle, Import: rec.Id},
		{User: me.Id, At: time.Date(2020, 1, 1, 9, 5, 0, 0, time.UTC), Lat: 21, Lon: 21, Battery: -1, Source: points.SourceGoogle, Import: rec.Id},
	}); err != nil {
		t.Fatal(err)
	}

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/imports/" + rec.Id + "/undo",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`"status":"undone"`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 1 {
				t.Errorf("%d points left, want the phone's 1", n)
			}
			pos, err := app.FindFirstRecordByData(points.Positions, "user", me.Id)
			if err != nil || pos.GetFloat("lat") != 10 {
				t.Errorf("position %v, %v", pos, err)
			}
		},
	}
	s.Test(t)
}

func TestImportsAreOnlyTheirOwners(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	_, partnerToken := addUser(t, a, "sam@example.com", "member")
	rec := addImport(t, a, me, "preview")

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/imports/" + rec.Id + "/confirm",
		Headers:         map[string]string{"Authorization": partnerToken},
		ExpectedStatus:  http.StatusNotFound,
		ExpectedContent: []string{`"status":404`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if n := countPoints(t, app, me.Id); n != 0 {
				t.Errorf("%d points imported", n)
			}
		},
	}
	s.Test(t)
}

func TestAnImportThatFailedHalfwayCanOnlyBeUndone(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	rec := addImport(t, a, me, "failed") // with a preview of 5 points: it failed while importing

	s := tests.ApiScenario{
		Method:          http.MethodPost,
		URL:             "/api/app/imports/" + rec.Id + "/cancel",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusConflict,
		ExpectedContent: []string{`undo it instead`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}
