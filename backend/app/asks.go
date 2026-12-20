package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"

	"github.com/selfhostit/pusere/jobs"
	"github.com/selfhostit/pusere/points"
	"github.com/selfhostit/pusere/push"
)

// askFor is how long someone has to answer an Ask.
const askFor = 15 * time.Minute

// Ask: you ask someone where they are, they get a notification and choose to share
// one fresh location from the web app, or not. The only location an ask produces is
// the one they chose to send (see "How Ask works" in docs/plan.md).
func registerAsks(app core.App) {
	onServe(app, func(se *core.ServeEvent) {
		se.Router.POST("/api/app/asks", openAsk).Bind(apis.RequireAuth("users"))
		se.Router.POST("/api/app/asks/{id}/answer", answerAsk).Bind(apis.RequireAuth("users"))
	})
	jobs.MustAdd(app, "expire-asks", "*/5 * * * *", expireAsks)
}

// openAsk asks someone for their location, or returns the ask already open to
// them, so asking again can't turn into nagging.
func openAsk(e *core.RequestEvent) error {
	var body struct {
		To string `json:"to"`
	}
	if err := e.BindBody(&body); err != nil || body.To == "" || body.To == e.Auth.Id {
		return e.BadRequestError("Choose who to ask.", nil)
	}
	to, err := e.App.FindRecordById("users", body.To)
	if err != nil {
		return e.NotFoundError("That person isn't here.", nil)
	}
	if err := expireAsks(e.App); err != nil {
		return e.InternalServerError("", err)
	}
	open, err := e.App.FindFirstRecordByFilter("asks", "from = {:from} && to = {:to} && status = 'open'",
		dbx.Params{"from": e.Auth.Id, "to": to.Id})
	if err == nil {
		return e.JSON(http.StatusOK, open)
	}

	col, err := e.App.FindCachedCollectionByNameOrId("asks")
	if err != nil {
		return e.InternalServerError("", err)
	}
	ask := core.NewRecord(col)
	ask.Set("from", e.Auth.Id)
	ask.Set("to", to.Id)
	ask.Set("status", "open")
	ask.Set("expires", time.Now().Add(askFor))
	if err := e.App.Save(ask); err != nil {
		return e.InternalServerError("", err)
	}
	push.ToUser(e.App, to.Id, push.Message{
		Title: displayName(e.Auth) + " asks where you are",
		Body:  "Share your location now, or not.",
		URL:   "/?ask=" + ask.Id,
		Tag:   "ask-" + ask.Id,
		Actions: []push.Action{
			{Action: "share", Title: "Share"},
			{Action: "decline", Title: "Not now"},
		},
	})
	return e.JSON(http.StatusOK, ask)
}

// answerAsk is the asked person's answer: one location taken by the web app, or no.
func answerAsk(e *core.RequestEvent) error {
	ask, err := e.App.FindRecordById("asks", e.Request.PathValue("id"))
	if err != nil || ask.GetString("to") != e.Auth.Id {
		return e.NotFoundError("This ask isn't for you.", nil)
	}
	var body struct {
		Share    bool    `json:"share"`
		Lat      float64 `json:"lat"`
		Lon      float64 `json:"lon"`
		Accuracy float64 `json:"accuracy"`
	}
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("Could not read the answer.", nil)
	}
	if ask.GetString("status") != "open" || time.Now().After(ask.GetDateTime("expires").Time()) {
		return e.Error(http.StatusConflict, "This ask has already closed.", nil)
	}

	now := time.Now().UTC().Truncate(time.Second)
	ask.Set("answered_at", now)
	asker := ask.GetString("from")
	if !body.Share {
		ask.Set("status", "declined")
		if err := e.App.Save(ask); err != nil {
			return e.InternalServerError("", err)
		}
		push.ToUser(e.App, asker, push.Message{
			Title:  displayName(e.Auth) + " can't share right now",
			Tag:    "ask-" + ask.Id,
			Silent: true,
		})
		return e.JSON(http.StatusOK, ask)
	}

	// a browser always gives an accuracy, so none means no location was taken
	if body.Accuracy <= 0 {
		return e.BadRequestError("No location was taken.", nil)
	}
	_, err = points.Save(e.App, points.Point{
		User: e.Auth.Id, At: now, Lat: body.Lat, Lon: body.Lon, Accuracy: body.Accuracy,
		Battery: -1, Source: points.SourceAsk,
	})
	if errors.Is(err, points.ErrInvalid) {
		return e.BadRequestError("That location isn't valid.", nil)
	}
	if err != nil {
		return e.InternalServerError("", err)
	}
	at, _ := types.ParseDateTime(now)
	if p, err := e.App.FindFirstRecordByFilter(points.Collection, "user = {:user} && at = {:at}",
		dbx.Params{"user": e.Auth.Id, "at": at.String()}); err == nil {
		ask.Set("point", p.Id)
	}
	ask.Set("status", "shared")
	if err := e.App.Save(ask); err != nil {
		return e.InternalServerError("", err)
	}
	push.ToUser(e.App, asker, push.Message{
		Title: displayName(e.Auth) + " shared their location",
		URL:   "/",
		Tag:   "ask-" + ask.Id,
	})
	return e.JSON(http.StatusOK, ask)
}

// expireAsks closes the asks nobody answered in time and tells each asker, quietly.
func expireAsks(app core.App) error {
	now, _ := types.ParseDateTime(time.Now())
	asks, err := app.FindAllRecords("asks",
		dbx.HashExp{"status": "open"},
		dbx.NewExp("expires < {:now}", dbx.Params{"now": now.String()}))
	if err != nil {
		return err
	}
	for _, ask := range asks {
		ask.Set("status", "expired")
		if err := app.Save(ask); err != nil {
			return err
		}
		name := "They"
		if u, err := app.FindRecordById("users", ask.GetString("to")); err == nil {
			name = displayName(u)
		}
		push.ToUser(app, ask.GetString("from"), push.Message{
			Title:  name + " didn't answer your ask",
			Tag:    "ask-" + ask.Id,
			Silent: true,
		})
	}
	return nil
}
