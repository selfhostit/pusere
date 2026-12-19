package app_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/pocketbase/pocketbase/tests"
)

func TestMapFilesAreServedInPieces(t *testing.T) {
	a := newApp(t)
	dir := filepath.Join(a.DataDir(), "maps")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "area.pmtiles"), []byte("PMTiles-header-and-tiles"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := tests.ApiScenario{
		Method:             http.MethodGet,
		URL:                "/maps/area.pmtiles",
		Headers:            map[string]string{"Range": "bytes=0-6"},
		ExpectedStatus:     http.StatusPartialContent,
		ExpectedContent:    []string{"PMTiles"},
		NotExpectedContent: []string{"header"},
		TestAppFactory:     func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}

func TestAMissingMapIsNotFound(t *testing.T) {
	a := newApp(t)
	s := tests.ApiScenario{
		Method:          http.MethodGet,
		URL:             "/maps/area.pmtiles",
		ExpectedStatus:  http.StatusNotFound,
		ExpectedContent: []string{`"status":404`},
		TestAppFactory:  func(testing.TB) *tests.TestApp { return a },
	}
	s.Test(t)
}
