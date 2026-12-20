package app

import (
	"net/http"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"github.com/selfhostit/pusere/jobs"
	"github.com/selfhostit/pusere/points"
)

// Privacy: pausing is a field on your own user record (hidden from others by the
// positions rule and backend/access), deleting your history is a route, and a
// nightly job keeps history only as long as each person chose.
func registerPrivacy(app core.App) {
	onServe(app, func(se *core.ServeEvent) {
		se.Router.POST("/api/app/points/delete", deleteMyPoints).Bind(apis.RequireAuth("users"))
	})
	jobs.MustAdd(app, "keep-history", "30 3 * * *", applyRetention)
}

// deleteMyPoints deletes the signed-in person's points in a range of time.
func deleteMyPoints(e *core.RequestEvent) error {
	var body struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
	}
	if err := e.BindBody(&body); err != nil || body.From.IsZero() || !body.To.After(body.From) {
		return e.BadRequestError("Choose a start and an end.", nil)
	}
	n, err := points.DeleteRange(e.App, e.Auth.Id, body.From, body.To)
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.JSON(http.StatusOK, map[string]int64{"deleted": n})
}

// applyRetention deletes the points older than each person keeps.
func applyRetention(app core.App) error {
	users, err := app.FindAllRecords("users", dbx.NewExp("keep_days > 0"))
	if err != nil {
		return err
	}
	for _, u := range users {
		before := time.Now().AddDate(0, 0, -u.GetInt("keep_days"))
		if _, err := points.DeleteRange(app, u.Id, time.Time{}, before); err != nil {
			return err
		}
	}
	return nil
}
