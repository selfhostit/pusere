// Package points is the only code that writes locations: it stores a point once per
// person and second, and keeps each person's live position on their newest point.
// Every source (OwnTracks, Ask, imports) saves through Save.
package points

import (
	"database/sql"
	"errors"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

// The collections this package writes.
const (
	Collection = "points"
	Positions  = "positions"
)

// Sources a point can come from (the points collection's source field).
const (
	SourceOwnTracks = "owntracks"
	SourceAsk       = "ask" // shared from the web app, answering an Ask
)

// Point is one location of one person.
type Point struct {
	User     string // users record id
	Device   string // devices record id, empty when not from a phone
	At       time.Time
	Lat, Lon float64
	Accuracy float64 // meters
	Altitude float64 // meters
	Speed    float64 // km/h
	Course   float64 // degrees
	Battery  int     // percent, -1 when unknown
	Charging bool
	Trigger  string
	Source   string
}

// ErrInvalid is returned for a point outside the map or without a time.
var ErrInvalid = errors.New("invalid point")

// Save stores p unless its person already has a point at that second, and moves
// their live position to p when it is their newest. It reports whether p was new.
func Save(app core.App, p Point) (bool, error) {
	if p.User == "" || p.At.IsZero() || p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
		return false, ErrInvalid
	}
	at, err := types.ParseDateTime(p.At.UTC().Truncate(time.Second))
	if err != nil {
		return false, err
	}
	created := false
	err = app.RunInTransaction(func(tx core.App) error {
		_, err := tx.FindFirstRecordByFilter(Collection, "user = {:user} && at = {:at}",
			dbx.Params{"user": p.User, "at": at.String()})
		if err == nil {
			return nil // already have it, from an earlier post or import
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		col, err := tx.FindCachedCollectionByNameOrId(Collection)
		if err != nil {
			return err
		}
		rec := core.NewRecord(col)
		rec.Set("user", p.User)
		rec.Set("device", p.Device)
		rec.Set("at", at)
		rec.Set("lat", p.Lat)
		rec.Set("lon", p.Lon)
		rec.Set("accuracy", p.Accuracy)
		rec.Set("altitude", p.Altitude)
		rec.Set("speed", p.Speed)
		rec.Set("course", p.Course)
		rec.Set("battery", p.Battery)
		rec.Set("charging", p.Charging)
		rec.Set("trigger", p.Trigger)
		rec.Set("source", p.Source)
		if err := tx.Save(rec); err != nil {
			return err
		}
		created = true
		return movePosition(tx, rec)
	})
	return created, err
}

// movePosition points the person's live position at rec, unless it already shows a
// newer point (an old point arriving late from a phone's queue, or an import).
func movePosition(tx core.App, rec *core.Record) error {
	user := rec.GetString("user")
	pos, err := tx.FindFirstRecordByData(Positions, "user", user)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		col, err := tx.FindCachedCollectionByNameOrId(Positions)
		if err != nil {
			return err
		}
		pos = core.NewRecord(col)
		pos.Set("user", user)
	case err != nil:
		return err
	case !pos.GetDateTime("at").Time().Before(rec.GetDateTime("at").Time()):
		return nil
	}
	pos.Set("point", rec.Id)
	for _, field := range []string{"at", "lat", "lon", "accuracy", "battery", "charging"} {
		pos.Set(field, rec.Get(field))
	}
	return tx.Save(pos)
}

// DeleteRange deletes a person's points from from up to (not including) to, and
// moves their live position back to their newest remaining point. A zero from
// means from the start. It returns how many points were deleted.
func DeleteRange(app core.App, user string, from, to time.Time) (int64, error) {
	var deleted int64
	err := app.RunInTransaction(func(tx core.App) error {
		start, err := types.ParseDateTime(from.UTC())
		if err != nil {
			return err
		}
		end, err := types.ParseDateTime(to.UTC())
		if err != nil {
			return err
		}
		res, err := tx.DB().Delete(Collection, dbx.And(
			dbx.HashExp{"user": user},
			dbx.NewExp("at >= {:from} AND at < {:to}", dbx.Params{"from": start.String(), "to": end.String()}),
		)).Execute()
		if err != nil {
			return err
		}
		deleted, _ = res.RowsAffected()
		if deleted == 0 {
			return nil
		}
		return resetPosition(tx, user)
	})
	return deleted, err
}

// resetPosition puts a person's live position on their newest point, or removes it
// when they have none left.
func resetPosition(tx core.App, user string) error {
	pos, err := tx.FindFirstRecordByData(Positions, "user", user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if pos != nil {
		if err := tx.Delete(pos); err != nil {
			return err
		}
	}
	newest, err := tx.FindRecordsByFilter(Collection, "user = {:user}", "-at", 1, 0, dbx.Params{"user": user})
	if err != nil || len(newest) == 0 {
		return err
	}
	return movePosition(tx, newest[0])
}
