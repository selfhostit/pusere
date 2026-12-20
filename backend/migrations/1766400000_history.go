package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// History: the household's named places, and Ask for a day (day_shares), which
// opens one calendar day of someone's history to one other person. The history
// itself is only read through /api/app/track, which checks backend/access.
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		people := types.Pointer(`@request.auth.collectionName = "users"`)

		places := core.NewBaseCollection("places")
		places.Fields.Add(
			&core.TextField{Name: "name", Required: true, Max: 60},
			&core.NumberField{Name: "lat"},
			&core.NumberField{Name: "lon"},
			&core.NumberField{Name: "radius", OnlyInt: true, Min: types.Pointer(10.0), Max: types.Pointer(5000.0)},
			&core.RelationField{Name: "by", MaxSelect: 1, CollectionId: users.Id},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		// shared by the household: anyone can name, rename or remove a place
		places.ListRule, places.ViewRule, places.UpdateRule, places.DeleteRule = people, people, people, people
		places.CreateRule = types.Pointer(`@request.auth.collectionName = "users" && @request.body.by = @request.auth.id`)
		if err := app.Save(places); err != nil {
			return err
		}

		shares := core.NewBaseCollection("day_shares")
		shares.Fields.Add(
			&core.RelationField{Name: "owner", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.RelationField{Name: "viewer", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.TextField{Name: "day", Required: true, Pattern: `^\d{4}-\d{2}-\d{2}$`},
			// the owner's time zone when they shared, which sets where the day starts and ends
			&core.TextField{Name: "tz", Max: 60},
			&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"open", "shared", "declined", "expired", "revoked"}},
			&core.DateField{Name: "expires", Required: true},
			&core.DateField{Name: "answered_at"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		shares.AddIndex("idx_day_shares_owner_viewer_day", false, "owner, viewer, day", "")
		both := types.Pointer(`owner = @request.auth.id || viewer = @request.auth.id`)
		shares.ListRule, shares.ViewRule = both, both
		return app.Save(shares)
	}, func(app core.App) error {
		for _, name := range []string{"day_shares", "places"} {
			col, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			if err := app.Delete(col); err != nil {
				return err
			}
		}
		return nil
	})
}
