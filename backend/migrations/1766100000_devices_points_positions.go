package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Phones (devices), the locations they report (points) and each person's newest
// location (positions). Only the server writes points and positions, through
// backend/points; people read their own points, and everyone signed in sees the
// live positions. See the privacy table in docs/plan.md.
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		own := types.Pointer(`user = @request.auth.id`)

		devices := core.NewBaseCollection("devices")
		devices.Fields.Add(
			&core.RelationField{Name: "user", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.TextField{Name: "name", Required: true, Max: 60},
			// sha256 of the token OwnTracks signs in with; the token itself is shown once
			&core.TextField{Name: "token_hash", Required: true, Hidden: true, Max: 64},
			&core.DateField{Name: "last_seen"},
			&core.NumberField{Name: "battery", OnlyInt: true},
			&core.BoolField{Name: "charging"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		devices.AddIndex("idx_devices_user", false, "user", "")
		// made through POST /api/app/devices, which hands out the token
		devices.ListRule, devices.ViewRule, devices.DeleteRule = own, own, own
		devices.UpdateRule = types.Pointer(`user = @request.auth.id && @request.body.user:isset = false && @request.body.token_hash:isset = false`)
		if err := app.Save(devices); err != nil {
			return err
		}

		points := core.NewBaseCollection("points")
		points.Fields.Add(
			&core.RelationField{Name: "user", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.RelationField{Name: "device", MaxSelect: 1, CollectionId: devices.Id},
			&core.DateField{Name: "at", Required: true},
			// not Required: 0 is a real latitude and longitude
			&core.NumberField{Name: "lat"},
			&core.NumberField{Name: "lon"},
			&core.NumberField{Name: "accuracy"},
			&core.NumberField{Name: "altitude"},
			&core.NumberField{Name: "speed"},
			&core.NumberField{Name: "course"},
			&core.NumberField{Name: "battery", OnlyInt: true},
			&core.BoolField{Name: "charging"},
			&core.TextField{Name: "trigger", Max: 20},
			&core.SelectField{Name: "source", Required: true, MaxSelect: 1, Values: []string{"owntracks", "ask", "web", "google", "pusere"}},
		)
		points.AddIndex("idx_points_user_at", true, "user, at", "")
		points.ListRule, points.ViewRule = own, own
		if err := app.Save(points); err != nil {
			return err
		}

		positions := core.NewBaseCollection("positions")
		positions.Fields.Add(
			&core.RelationField{Name: "user", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.RelationField{Name: "point", MaxSelect: 1, CollectionId: points.Id},
			&core.DateField{Name: "at", Required: true},
			&core.NumberField{Name: "lat"},
			&core.NumberField{Name: "lon"},
			&core.NumberField{Name: "accuracy"},
			&core.NumberField{Name: "battery", OnlyInt: true},
			&core.BoolField{Name: "charging"},
		)
		positions.AddIndex("idx_positions_user", true, "user", "")
		people := types.Pointer(`@request.auth.collectionName = "users"`)
		positions.ListRule, positions.ViewRule = people, people
		return app.Save(positions)
	}, func(app core.App) error {
		for _, name := range []string{"positions", "points", "devices"} {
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
