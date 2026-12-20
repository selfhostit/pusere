package app_test

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/tests"
)

func TestExportARangeAsGPX(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	partner, _ := addUser(t, a, "sam@example.com", "member")
	saveDay(t, a, me.Id)
	saveDay(t, a, partner.Id)

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/app/export?format=gpx&from=2026-12-12&to=2026-12-12&tz=UTC",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{`<trkpt lat="50" lon="4"><time>2026-12-12T08:00:00Z</time>`, `lat="50.01"`},
		// the next day isn't in it
		NotExpectedContent: []string{`lat="51"`},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			if cd := res.Header.Get("Content-Disposition"); !strings.Contains(cd, `filename="Pusere 2026-12-12.gpx"`) {
				t.Errorf("Content-Disposition %q", cd)
			}
		},
	}
	s.Test(t)
}

func TestExportWithAFileToken(t *testing.T) {
	a := newApp(t)
	me, _ := addUser(t, a, "alex@example.com", "owner")
	saveDay(t, a, me.Id)
	fileToken, err := me.NewFileToken()
	if err != nil {
		t.Fatal(err)
	}

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/app/export?format=csv&from=2026-12-12&to=2026-12-13&tz=UTC&token=" + fileToken,
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{"2026-12-13T08:00:00Z,51,5,"},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestExportNeedsYouSignedIn(t *testing.T) {
	for name, query := range map[string]string{
		"no token": "",
		// a sign-in token isn't a download token
		"auth token": "auth",
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			_, token := addUser(t, a, "alex@example.com", "owner")
			url := "/api/app/export.zip"
			if query == "auth" {
				url += "?token=" + token
			}
			s := tests.ApiScenario{
				Method:          http.MethodGet,
				URL:             url,
				ExpectedStatus:  http.StatusUnauthorized,
				ExpectedContent: []string{`"status":401`},
				TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
			}
			s.Test(t)
		})
	}
}

func TestExportEverythingAsAZip(t *testing.T) {
	a := newApp(t)
	me, token := addUser(t, a, "alex@example.com", "owner")
	saveDay(t, a, me.Id)
	savePoint(t, a, me.Id, time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC), 40, 3)

	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/api/app/export.zip",
		Headers:         map[string]string{"Authorization": token},
		ExpectedStatus:  http.StatusOK,
		ExpectedContent: []string{"README.txt"},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
		AfterTestFunc: func(t testing.TB, app *tests.TestApp, res *http.Response) {
			body, _ := io.ReadAll(res.Body)
			z, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, f := range z.File {
				names = append(names, f.Name)
			}
			sort.Strings(names)
			want := "README.txt gpx/2025.gpx gpx/2026.gpx places.json points.csv points.geojson"
			if got := strings.Join(names, " "); got != want {
				t.Errorf("files %q, want %q", got, want)
			}
		},
	}
	s.Test(t)
}
