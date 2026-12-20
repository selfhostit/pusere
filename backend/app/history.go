package app

import (
	"net/http"
	"sort"
	"time"
	_ "time/tzdata" // time zones for days, also in a container without them

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"

	"github.com/selfhostit/pusere/access"
	"github.com/selfhostit/pusere/geo"
	"github.com/selfhostit/pusere/jobs"
	"github.com/selfhostit/pusere/points"
	"github.com/selfhostit/pusere/push"
)

const (
	// shareFor is how long someone has to answer an Ask for a day
	shareFor = 24 * time.Hour
	// a stay is anywhere someone was within stayRadius for stayMinimum or more
	stayRadius  = 100.0 // meters
	stayMinimum = 10 * time.Minute
	// points less precise than this are left out of the route
	worstAccuracy = 500.0 // meters
	// the route leaves out points closer than this to the line it draws
	simplifyTolerance = 10.0 // meters
)

// History: one day of someone's route and stays, read only through /api/app/track,
// which lets you see your own days and the days others shared with you (Ask for a
// day). Places are a plain collection, named from the web app.
func registerHistory(app core.App) {
	onServe(app, func(se *core.ServeEvent) {
		auth := apis.RequireAuth("users")
		se.Router.GET("/api/app/track", track).Bind(auth)
		se.Router.POST("/api/app/day-shares", askForDay).Bind(auth)
		se.Router.POST("/api/app/day-shares/{id}/answer", answerDayShare).Bind(auth)
		se.Router.POST("/api/app/day-shares/{id}/revoke", revokeDayShare).Bind(auth)
	})
	jobs.MustAdd(app, "expire-day-shares", "*/15 * * * *", expireDayShares)
}

// dayBounds is the start and end of a calendar day (YYYY-MM-DD) in a time zone,
// the server's when tz is empty or unknown.
func dayBounds(day, tz string) (time.Time, time.Time, error) {
	loc := time.Local
	if tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	start, err := time.ParseInLocation("2006-01-02", day, loc)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, start.AddDate(0, 0, 1), nil
}

type stayJSON struct {
	Name string    `json:"name,omitempty"` // from an import
	Lat  float64   `json:"lat"`
	Lon  float64   `json:"lon"`
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

type trackJSON struct {
	Day  string    `json:"day"`
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// [lon, lat, unix seconds] along the route, simplified for drawing
	Track    [][3]float64 `json:"track"`
	Stays    []stayJSON   `json:"stays"`
	Distance float64      `json:"distance"` // meters
}

// track is one person's day: GET /api/app/track?day=2026-12-12&tz=Europe/Brussels
// for your own, or &user=<id> for a day someone shared with you (in their time zone).
func track(e *core.RequestEvent) error {
	q := e.Request.URL.Query()
	owner, day := q.Get("user"), q.Get("day")
	if owner == "" {
		owner = e.Auth.Id
	}
	ok, tz := access.SeesDay(e.App, e.Auth.Id, owner, day)
	if !ok {
		return e.ForbiddenError("Ask for this day first.", nil)
	}
	if owner == e.Auth.Id {
		tz = q.Get("tz")
	}
	from, to, err := dayBounds(day, tz)
	if err != nil {
		return e.BadRequestError("Choose a day.", nil)
	}
	pts, err := loadTrack(e.App, owner, from, to)
	if err != nil {
		return e.InternalServerError("", err)
	}

	out := trackJSON{Day: day, From: from, To: to, Track: [][3]float64{}, Stays: []stayJSON{}, Distance: geo.Length(pts)}
	for _, p := range geo.Simplify(pts, simplifyTolerance) {
		out.Track = append(out.Track, [3]float64{p.Lon, p.Lat, float64(p.At.Unix())})
	}
	imported, err := importedStays(e.App, owner, from, to)
	if err != nil {
		return e.InternalServerError("", err)
	}
	out.Stays = append(out.Stays, imported...)
	for _, s := range geo.Stays(pts, stayRadius, stayMinimum) {
		if !overlaps(imported, s.From, s.To) {
			out.Stays = append(out.Stays, stayJSON{Lat: s.Lat, Lon: s.Lon, From: s.From, To: s.To})
		}
	}
	sort.Slice(out.Stays, func(i, j int) bool { return out.Stays[i].From.Before(out.Stays[j].From) })
	return e.JSON(http.StatusOK, out)
}

// importedStays are the visits an import named that start in a range.
func importedStays(app core.App, user string, from, to time.Time) ([]stayJSON, error) {
	start, _ := types.ParseDateTime(from.UTC())
	end, _ := types.ParseDateTime(to.UTC())
	recs, err := app.FindRecordsByFilter(points.Stays, "user = {:user} && from >= {:start} && from < {:end}", "from", 0, 0,
		dbx.Params{"user": user, "start": start.String(), "end": end.String()})
	if err != nil {
		return nil, err
	}
	stays := make([]stayJSON, 0, len(recs))
	for _, r := range recs {
		stays = append(stays, stayJSON{
			Name: r.GetString("name"), Lat: r.GetFloat("lat"), Lon: r.GetFloat("lon"),
			From: r.GetDateTime("from").Time(), To: r.GetDateTime("to").Time(),
		})
	}
	return stays, nil
}

func overlaps(stays []stayJSON, from, to time.Time) bool {
	for _, s := range stays {
		if from.Before(s.To) && s.From.Before(to) {
			return true
		}
	}
	return false
}

// loadTrack is a person's precise enough points from from up to to, oldest first.
func loadTrack(app core.App, user string, from, to time.Time) ([]geo.Point, error) {
	start, _ := types.ParseDateTime(from.UTC())
	end, _ := types.ParseDateTime(to.UTC())
	var rows []struct {
		At       string  `db:"at"`
		Lat      float64 `db:"lat"`
		Lon      float64 `db:"lon"`
		Accuracy float64 `db:"accuracy"`
	}
	err := app.DB().Select("at", "lat", "lon", "accuracy").From(points.Collection).
		Where(dbx.HashExp{"user": user}).
		AndWhere(dbx.NewExp("at >= {:start} AND at < {:end}", dbx.Params{"start": start.String(), "end": end.String()})).
		OrderBy("at").
		All(&rows)
	if err != nil {
		return nil, err
	}
	pts := make([]geo.Point, 0, len(rows))
	for _, r := range rows {
		if r.Accuracy > worstAccuracy {
			continue
		}
		at, err := types.ParseDateTime(r.At)
		if err != nil {
			continue
		}
		pts = append(pts, geo.Point{Lat: r.Lat, Lon: r.Lon, At: at.Time()})
	}
	return pts, nil
}

// askForDay asks someone to share one day of their history: POST {owner, day}.
// Asking again returns the ask that's open, or the day if it's already shared.
func askForDay(e *core.RequestEvent) error {
	var body struct {
		Owner string `json:"owner"`
		Day   string `json:"day"`
	}
	if err := e.BindBody(&body); err != nil || body.Owner == "" || body.Owner == e.Auth.Id {
		return e.BadRequestError("Choose whose day to ask for.", nil)
	}
	date, err := time.Parse("2006-01-02", body.Day)
	if err != nil {
		return e.BadRequestError("Choose a day.", nil)
	}
	owner, err := e.App.FindRecordById("users", body.Owner)
	if err != nil {
		return e.NotFoundError("That person isn't here.", nil)
	}
	if err := expireDayShares(e.App); err != nil {
		return e.InternalServerError("", err)
	}
	existing, err := e.App.FindFirstRecordByFilter("day_shares",
		"owner = {:owner} && viewer = {:viewer} && day = {:day} && (status = 'open' || status = 'shared')",
		dbx.Params{"owner": owner.Id, "viewer": e.Auth.Id, "day": body.Day})
	if err == nil {
		return e.JSON(http.StatusOK, existing)
	}

	col, err := e.App.FindCachedCollectionByNameOrId("day_shares")
	if err != nil {
		return e.InternalServerError("", err)
	}
	share := core.NewRecord(col)
	share.Set("owner", owner.Id)
	share.Set("viewer", e.Auth.Id)
	share.Set("day", body.Day)
	share.Set("status", "open")
	share.Set("expires", time.Now().Add(shareFor))
	if err := e.App.Save(share); err != nil {
		return e.InternalServerError("", err)
	}
	push.ToUser(e.App, owner.Id, push.Message{
		Title: displayName(e.Auth) + " asks to see your " + date.Format("2 January"),
		Body:  "Share that one day of your history, or not.",
		URL:   "/?day-share=" + share.Id,
		Tag:   "day-share-" + share.Id,
		Actions: []push.Action{
			{Action: "share", Title: "Share"},
			{Action: "decline", Title: "Not now"},
		},
	})
	return e.JSON(http.StatusOK, share)
}

// answerDayShare is the owner's answer: POST {share, tz}. Sharing opens that one
// day, in the owner's time zone, to the person who asked.
func answerDayShare(e *core.RequestEvent) error {
	share, err := e.App.FindRecordById("day_shares", e.Request.PathValue("id"))
	if err != nil || share.GetString("owner") != e.Auth.Id {
		return e.NotFoundError("This ask isn't for you.", nil)
	}
	var body struct {
		Share bool   `json:"share"`
		TZ    string `json:"tz"`
	}
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("Could not read the answer.", nil)
	}
	if share.GetString("status") != "open" || time.Now().After(share.GetDateTime("expires").Time()) {
		return e.Error(http.StatusConflict, "This ask has already closed.", nil)
	}
	share.Set("answered_at", time.Now())
	date, _ := time.Parse("2006-01-02", share.GetString("day"))
	msg := push.Message{Tag: "day-share-" + share.Id}
	if body.Share {
		if _, err := time.LoadLocation(body.TZ); err != nil || body.TZ == "Local" {
			body.TZ = ""
		}
		share.Set("status", "shared")
		share.Set("tz", body.TZ)
		msg.Title = displayName(e.Auth) + " shared their " + date.Format("2 January")
		msg.URL = "/#/history?user=" + e.Auth.Id + "&day=" + share.GetString("day")
	} else {
		share.Set("status", "declined")
		msg.Title = displayName(e.Auth) + " won't share their " + date.Format("2 January")
		msg.Silent = true
	}
	if err := e.App.Save(share); err != nil {
		return e.InternalServerError("", err)
	}
	push.ToUser(e.App, share.GetString("viewer"), msg)
	return e.JSON(http.StatusOK, share)
}

// revokeDayShare takes a shared day back.
func revokeDayShare(e *core.RequestEvent) error {
	share, err := e.App.FindRecordById("day_shares", e.Request.PathValue("id"))
	if err != nil || share.GetString("owner") != e.Auth.Id {
		return e.NotFoundError("This day isn't yours.", nil)
	}
	if share.GetString("status") != "shared" {
		return e.Error(http.StatusConflict, "This day isn't shared.", nil)
	}
	share.Set("status", "revoked")
	if err := e.App.Save(share); err != nil {
		return e.InternalServerError("", err)
	}
	return e.JSON(http.StatusOK, share)
}

// expireDayShares closes the asks for a day nobody answered in time.
func expireDayShares(app core.App) error {
	now, _ := types.ParseDateTime(time.Now())
	shares, err := app.FindAllRecords("day_shares",
		dbx.HashExp{"status": "open"},
		dbx.NewExp("expires < {:now}", dbx.Params{"now": now.String()}))
	if err != nil {
		return err
	}
	for _, s := range shares {
		s.Set("status", "expired")
		if err := app.Save(s); err != nil {
			return err
		}
	}
	return nil
}
