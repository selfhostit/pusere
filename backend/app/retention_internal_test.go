package app

import (
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"

	"github.com/selfhostit/pusere/points"
)

func TestRetentionKeepsHistoryAsLongAsEachPersonChose(t *testing.T) {
	a, err := tests.NewTestAppWithConfig(core.BaseAppConfig{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cleanup()
	users, err := a.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	person := func(email string, keep int) *core.Record {
		u := core.NewRecord(users)
		u.SetEmail(email)
		u.SetPassword("password123")
		u.Set("keep_days", keep)
		if err := a.Save(u); err != nil {
			t.Fatal(err)
		}
		for _, age := range []int{1, 40, 400} {
			at := time.Now().AddDate(0, 0, -age)
			if _, err := points.Save(a, points.Point{User: u.Id, At: at, Lat: 1, Lon: 1, Battery: -1, Source: points.SourceOwnTracks}); err != nil {
				t.Fatal(err)
			}
		}
		return u
	}
	month := person("alex@example.com", 30)
	forever := person("sam@example.com", 0)

	if err := applyRetention(a); err != nil {
		t.Fatal(err)
	}
	for u, want := range map[*core.Record]int{month: 1, forever: 3} {
		recs, err := a.FindAllRecords(points.Collection, dbx.HashExp{"user": u.Id})
		if err != nil {
			t.Fatal(err)
		}
		if len(recs) != want {
			t.Errorf("%s has %d points, want %d", u.Email(), len(recs), want)
		}
	}
}
