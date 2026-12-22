package app

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/security"
	"github.com/pocketbase/pocketbase/tools/types"

	"github.com/selfhostit/pusere/access"
	"github.com/selfhostit/pusere/formats"
	"github.com/selfhostit/pusere/points"
)

// Phones report through OwnTracks in HTTP mode: each phone is a devices record and
// signs in with its id and a token that only its owner saw, once.
func registerOwnTracks(app core.App) {
	onServe(app, func(se *core.ServeEvent) {
		se.Router.POST("/api/app/owntracks", ownTracksReport)
		se.Router.POST("/api/app/devices", addDevice).Bind(apis.RequireAuth("users"))
	})
}

// ownTracksReport stores a location a phone posted and answers with the others'
// latest positions, so OwnTracks shows them on its own map too. Coordinates never
// go into errors or logs.
func ownTracksReport(e *core.RequestEvent) error {
	id, token, ok := e.Request.BasicAuth()
	if !ok {
		return ownTracksUnauthorized(e)
	}
	device, err := e.App.FindRecordById("devices", id)
	if err != nil || !tokenMatches(device.GetString("token_hash"), token) {
		return ownTracksUnauthorized(e)
	}
	body, err := io.ReadAll(io.LimitReader(e.Request.Body, 64<<10))
	if err != nil {
		return e.BadRequestError("Could not read the message.", nil)
	}
	loc, isLocation, err := formats.ParseOwnTracks(body)
	if err != nil {
		return e.BadRequestError("Not an OwnTracks message.", nil)
	}
	user := device.GetString("user")
	owner, err := e.App.FindRecordById("users", user)
	if err != nil {
		return ownTracksUnauthorized(e)
	}
	now := time.Now()
	// paused with "pause recording": the server drops what the phone sends
	if isLocation && access.Recording(owner, now) {
		_, err := points.Save(e.App, points.Point{
			User: user, Device: device.Id, At: loc.At,
			Lat: loc.Lat, Lon: loc.Lon, Accuracy: loc.Accuracy, Altitude: loc.Altitude,
			Speed: loc.Speed, Course: loc.Course, Battery: loc.Battery, Charging: loc.Charging,
			Trigger: loc.Trigger, Source: points.SourceOwnTracks,
		})
		if err != nil {
			return e.BadRequestError("Could not save the location.", nil)
		}
		if err := points.Reported(e.App, user, now, loc.At, loc.Battery, loc.Charging); err != nil {
			return e.InternalServerError("", nil)
		}
		device.Set("last_seen", types.NowDateTime())
		if loc.Battery >= 0 {
			device.Set("battery", loc.Battery)
		}
		device.Set("charging", loc.Charging)
		if err := e.App.Save(device); err != nil {
			return e.InternalServerError("", nil)
		}
	}
	friends, err := othersPositions(e.App, user, now)
	if err != nil {
		return e.InternalServerError("", nil)
	}
	return e.JSON(http.StatusOK, formats.OwnTracksReply(friends))
}

func ownTracksUnauthorized(e *core.RequestEvent) error {
	e.Response.Header().Set("WWW-Authenticate", `Basic realm="Pusere"`)
	return e.UnauthorizedError("Unknown phone or token.", nil)
}

// othersPositions is everyone's latest position but user's own, leaving out whoever
// paused.
func othersPositions(app core.App, user string, now time.Time) ([]formats.OwnTracksFriend, error) {
	recs, err := app.FindAllRecords(points.Positions, dbx.Not(dbx.HashExp{"user": user}))
	if err != nil {
		return nil, err
	}
	friends := make([]formats.OwnTracksFriend, 0, len(recs))
	for _, p := range recs {
		u, err := app.FindRecordById("users", p.GetString("user"))
		if err != nil || !access.SeesLive(user, u, now) {
			continue
		}
		name := displayName(u)
		friends = append(friends, formats.OwnTracksFriend{
			ID: p.GetString("user"), Name: name,
			Lat: p.GetFloat("lat"), Lon: p.GetFloat("lon"), At: p.GetDateTime("at").Time(),
			Accuracy: p.GetFloat("accuracy"), Battery: p.GetInt("battery"),
		})
	}
	return friends, nil
}

// addDevice adds a phone for the signed-in person and returns its OwnTracks
// configuration. This is the only time the token is shown.
func addDevice(e *core.RequestEvent) error {
	var body struct {
		Name string `json:"name"`
	}
	if err := e.BindBody(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		return e.BadRequestError("Give the phone a name.", nil)
	}
	col, err := e.App.FindCollectionByNameOrId("devices")
	if err != nil {
		return e.InternalServerError("", err)
	}
	token := security.RandomString(40)
	device := core.NewRecord(col)
	device.Set("user", e.Auth.Id)
	device.Set("name", strings.TrimSpace(body.Name))
	device.Set("token_hash", hashToken(token))
	if err := e.App.Save(device); err != nil {
		return e.BadRequestError("Could not add the phone.", err)
	}

	config := formats.OwnTracksConfig(publicURL(e.Request)+"/api/app/owntracks", device.Id, token, displayName(e.Auth))
	link, err := formats.OwnTracksConfigLink(config)
	if err != nil {
		return e.InternalServerError("", err)
	}
	return e.JSON(http.StatusOK, map[string]any{
		"id":     device.Id,
		"name":   device.GetString("name"),
		"url":    config["url"],
		"token":  token,
		"link":   link,
		"config": config,
	})
}

// displayName is how a person is called in messages: their name, or the part of
// their email before the @ (as in the web app's people.ts).
func displayName(u *core.Record) string {
	if name := strings.TrimSpace(u.GetString("name")); name != "" {
		return name
	}
	return strings.SplitN(u.Email(), "@", 2)[0]
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func tokenMatches(hash, token string) bool {
	return hash != "" && subtle.ConstantTimeCompare([]byte(hash), []byte(hashToken(token))) == 1
}

// publicURL is the address people reach this server at: https on the tailnet,
// plain http when running on this machine for development.
func publicURL(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "https"
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if r.TLS == nil && (host == "localhost" || net.ParseIP(host).IsLoopback()) {
			scheme = "http"
		}
	}
	return scheme + "://" + r.Host
}
