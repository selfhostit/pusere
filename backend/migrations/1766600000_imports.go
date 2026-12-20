package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Imports: each upload of a Google Timeline or Pusere file is an imports record
// that the server fills in as it reads the file. The points it adds are linked to
// it, and so are the visits (stays) a Google file names, so an import can be undone.
// Only the server writes these; each person reads their own.
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		own := types.Pointer(`user = @request.auth.id`)

		imports := core.NewBaseCollection("imports")
		imports.Fields.Add(
			&core.RelationField{Name: "user", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.TextField{Name: "file_name", Max: 200},
			&core.NumberField{Name: "size", OnlyInt: true},
			&core.TextField{Name: "format", Max: 30},
			&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"reading", "preview", "running", "done", "failed", "undone"}},
			&core.NumberField{Name: "progress", OnlyInt: true}, // percent
			&core.NumberField{Name: "points", OnlyInt: true},   // in the file
			&core.NumberField{Name: "visits", OnlyInt: true},
			&core.DateField{Name: "first"},
			&core.DateField{Name: "last"},
			&core.NumberField{Name: "added_points", OnlyInt: true},
			&core.NumberField{Name: "added_visits", OnlyInt: true},
			&core.TextField{Name: "error", Max: 500},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		imports.ListRule, imports.ViewRule = own, own
		if err := app.Save(imports); err != nil {
			return err
		}

		stays := core.NewBaseCollection("stays")
		stays.Fields.Add(
			&core.RelationField{Name: "user", Required: true, MaxSelect: 1, CollectionId: users.Id, CascadeDelete: true},
			&core.TextField{Name: "name", Max: 200},
			&core.TextField{Name: "address", Max: 300},
			&core.NumberField{Name: "lat"},
			&core.NumberField{Name: "lon"},
			&core.DateField{Name: "from", Required: true},
			&core.DateField{Name: "to", Required: true},
			&core.RelationField{Name: "import", MaxSelect: 1, CollectionId: imports.Id},
		)
		stays.AddIndex("idx_stays_user_from", true, "user, `from`", "")
		stays.ListRule, stays.ViewRule = own, own
		if err := app.Save(stays); err != nil {
			return err
		}

		points, err := app.FindCollectionByNameOrId("points")
		if err != nil {
			return err
		}
		points.Fields.Add(&core.RelationField{Name: "import", MaxSelect: 1, CollectionId: imports.Id})
		points.AddIndex("idx_points_import", false, "import", "")
		return app.Save(points)
	}, func(app core.App) error {
		points, err := app.FindCollectionByNameOrId("points")
		if err != nil {
			return err
		}
		points.RemoveIndex("idx_points_import")
		points.Fields.RemoveByName("import")
		if err := app.Save(points); err != nil {
			return err
		}
		for _, name := range []string{"stays", "imports"} {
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
