// Package access is the one place that decides who sees whose location. The
// collection API rules mirror it (see the privacy table in docs/plan.md), and the
// tests in backend/app check both.
package access

import (
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// Paused reports whether a person has paused sharing at this moment.
func Paused(user *core.Record, now time.Time) bool {
	until := user.GetDateTime("paused_until")
	return !until.IsZero() && until.Time().After(now)
}

// Recording reports whether the server keeps the points a person's phone sends:
// always, unless they paused with "pause recording" too.
func Recording(user *core.Record, now time.Time) bool {
	return !(Paused(user, now) && user.GetBool("pause_recording"))
}

// SeesLive reports whether viewer may see owner's live position: their own always,
// anyone else's unless owner paused.
func SeesLive(viewer string, owner *core.Record, now time.Time) bool {
	return viewer == owner.Id || !Paused(owner, now)
}

// SeesDay reports whether viewer may see owner's history for one calendar day
// (YYYY-MM-DD): their own always, anyone else's only for a day the owner shared
// with them (Ask for a day). It returns the time zone the day is read in.
func SeesDay(app core.App, viewer, owner, day string) (bool, string) {
	if viewer == owner {
		return true, ""
	}
	share, err := app.FindFirstRecordByFilter("day_shares",
		"owner = {:owner} && viewer = {:viewer} && day = {:day} && status = 'shared'",
		dbx.Params{"owner": owner, "viewer": viewer, "day": day})
	if err != nil {
		return false, ""
	}
	return true, share.GetString("tz")
}
