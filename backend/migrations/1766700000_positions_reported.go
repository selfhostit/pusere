package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// When a person's phone last made contact. A phone that lies still sends its last
// location again with the time of that location, so `at` alone can't tell a phone
// that stopped reporting from one that hasn't moved.
func init() {
	m.Register(func(app core.App) error {
		positions, err := app.FindCollectionByNameOrId("positions")
		if err != nil {
			return err
		}
		positions.Fields.Add(&core.DateField{Name: "reported"})
		return app.Save(positions)
	}, func(app core.App) error {
		positions, err := app.FindCollectionByNameOrId("positions")
		if err != nil {
			return err
		}
		positions.Fields.RemoveByName("reported")
		return app.Save(positions)
	})
}
