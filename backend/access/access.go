// Package access is the one place that decides who sees whose location. The
// collection API rules mirror it (see the privacy table in docs/plan.md), and the
// tests in backend/app check both.
package access

import (
	"time"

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
