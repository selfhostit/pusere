package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Each person's privacy choices, on their own user record: pause sharing (and
// optionally recording) until a time, and how long to keep their history. Only
// they can change them, not the owner. A paused person's live position is hidden
// from everyone else (backend/access.SeesLive).
func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		users.Fields.Add(
			&core.DateField{Name: "paused_until"},
			&core.BoolField{Name: "pause_recording"},
			// 0 keeps everything (the default)
			&core.NumberField{Name: "keep_days", OnlyInt: true, Min: types.Pointer(0.0)},
		)
		users.UpdateRule = types.Pointer(`(id = @request.auth.id && @request.body.role:isset = false) || ` +
			`(@request.auth.role = "owner" && @request.body.paused_until:isset = false && ` +
			`@request.body.pause_recording:isset = false && @request.body.keep_days:isset = false)`)
		if err := app.Save(users); err != nil {
			return err
		}

		positions, err := app.FindCollectionByNameOrId("positions")
		if err != nil {
			return err
		}
		live := types.Pointer(`@request.auth.collectionName = "users" && ` +
			`(user = @request.auth.id || user.paused_until = "" || user.paused_until <= @now)`)
		positions.ListRule, positions.ViewRule = live, live
		return app.Save(positions)
	}, func(app core.App) error {
		positions, err := app.FindCollectionByNameOrId("positions")
		if err != nil {
			return err
		}
		people := types.Pointer(`@request.auth.collectionName = "users"`)
		positions.ListRule, positions.ViewRule = people, people
		if err := app.Save(positions); err != nil {
			return err
		}
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		users.Fields.RemoveByName("paused_until")
		users.Fields.RemoveByName("pause_recording")
		users.Fields.RemoveByName("keep_days")
		users.UpdateRule = types.Pointer(`(id = @request.auth.id && @request.body.role:isset = false) || @request.auth.role = "owner"`)
		return app.Save(users)
	})
}
