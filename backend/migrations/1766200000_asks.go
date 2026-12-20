package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Ask: one person asks another for a fresh location, which they share or not.
// Only the server writes asks (backend/app/asks.go); the two people in an ask can
// read it.
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		points, err := app.FindCollectionByNameOrId("points")
		if err != nil {
			return err
		}
		asks := core.NewBaseCollection("asks")
		asks.Fields.Add(
			&core.RelationField{Name: "from", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.RelationField{Name: "to", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"open", "shared", "declined", "expired"}},
			&core.DateField{Name: "expires", Required: true},
			&core.DateField{Name: "answered_at"},
			&core.RelationField{Name: "point", MaxSelect: 1, CollectionId: points.Id},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		asks.AddIndex("idx_asks_to_status", false, "to, status", "")
		both := types.Pointer(`from = @request.auth.id || to = @request.auth.id`)
		asks.ListRule, asks.ViewRule = both, both
		return app.Save(asks)
	}, func(app core.App) error {
		asks, err := app.FindCollectionByNameOrId("asks")
		if err != nil {
			return err
		}
		return app.Delete(asks)
	})
}
