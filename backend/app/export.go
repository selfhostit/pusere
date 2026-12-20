package app

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"

	"github.com/selfhostit/pusere/formats"
	"github.com/selfhostit/pusere/jobs"
	"github.com/selfhostit/pusere/points"
)

// Export: your own history as GPX, GeoJSON or CSV for any range, or everything in
// one zip, streamed so even years of points never sit in memory. No lock-in.
func registerExport(app core.App) {
	onServe(app, func(se *core.ServeEvent) {
		se.Router.GET("/api/app/export", exportRange)
		se.Router.GET("/api/app/export.zip", exportAll)
	})
	jobs.MustAdd(app, "monthly-export", "0 4 1 * *", monthlyExport)
}

// downloader is who asked for a download: signed in, or with a short-lived file
// token in ?token= (pb.files.getToken()), so the browser can download it directly.
func downloader(e *core.RequestEvent) (*core.Record, error) {
	if e.Auth != nil && e.Auth.Collection().Name == "users" {
		return e.Auth, nil
	}
	if token := e.Request.URL.Query().Get("token"); token != "" {
		rec, err := e.App.FindAuthRecordByToken(token, core.TokenTypeFile)
		if err == nil && rec.Collection().Name == "users" {
			return rec, nil
		}
	}
	return nil, errors.New("not signed in")
}

// exportRange is GET /api/app/export?format=gpx&from=2026-12-01&to=2026-12-12&tz=…,
// days inclusive, in the given time zone.
func exportRange(e *core.RequestEvent) error {
	user, err := downloader(e)
	if err != nil {
		return e.UnauthorizedError("Sign in to export.", nil)
	}
	q := e.Request.URL.Query()
	format := q.Get("format")
	from, _, err := dayBounds(q.Get("from"), q.Get("tz"))
	if err != nil {
		return e.BadRequestError("Choose the first day.", nil)
	}
	_, to, err := dayBounds(q.Get("to"), q.Get("tz"))
	if err != nil || !to.After(from) {
		return e.BadRequestError("Choose the last day.", nil)
	}
	name := "Pusere " + q.Get("from")
	if q.Get("to") != q.Get("from") {
		name += " to " + q.Get("to")
	}
	if _, err := formats.NewWriter(format, io.Discard, ""); err != nil {
		return e.BadRequestError("Choose GPX, GeoJSON or CSV.", nil)
	}

	e.Response.Header().Set("Content-Type", formats.ContentType(format))
	e.Response.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, name, format))
	e.Response.WriteHeader(http.StatusOK)
	w, _ := formats.NewWriter(format, e.Response, name)
	return writePoints(e.App, user.Id, from, to, w)
}

// exportAll is GET /api/app/export.zip: everything of yours, in one zip.
func exportAll(e *core.RequestEvent) error {
	user, err := downloader(e)
	if err != nil {
		return e.UnauthorizedError("Sign in to export.", nil)
	}
	name := "pusere-" + time.Now().Format("2006-01-02")
	e.Response.Header().Set("Content-Type", "application/zip")
	e.Response.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, name))
	e.Response.WriteHeader(http.StatusOK)
	return writeZip(e.App, e.Response, user, time.Time{}, time.Time{})
}

// monthlyExport writes last month's zip to pb_data/exports/<user id>/ for each
// person who turned it on.
func monthlyExport(app core.App) error {
	users, err := app.FindAllRecords("users", dbx.HashExp{"monthly_export": true})
	if err != nil {
		return err
	}
	now := time.Now()
	to := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	from := to.AddDate(0, -1, 0)
	for _, u := range users {
		dir := filepath.Join(app.DataDir(), "exports", u.Id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		path := filepath.Join(dir, "pusere-"+from.Format("2006-01")+".zip")
		f, err := os.OpenFile(path+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		err = writeZip(app, f, u, from, to)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path + ".new")
			return err
		}
		if err := os.Rename(path+".new", path); err != nil {
			return err
		}
	}
	return nil
}

// writeZip writes a person's points from from up to to (zero: all of them) as
// GeoJSON (Pusere imports it again), CSV and GPX per year, with the household's
// places and a README.
func writeZip(app core.App, out io.Writer, user *core.Record, from, to time.Time) error {
	z := zip.NewWriter(out)
	for _, format := range []string{"geojson", "csv"} {
		f, err := z.Create("points." + format)
		if err != nil {
			return err
		}
		w, _ := formats.NewWriter(format, f, "")
		if err := writePoints(app, user.Id, from, to, w); err != nil {
			return err
		}
	}
	if err := writeGPXByYear(app, z, user, from, to); err != nil {
		return err
	}

	places, err := app.FindAllRecords("places")
	if err != nil {
		return err
	}
	type placeJSON struct {
		Name   string  `json:"name"`
		Lat    float64 `json:"lat"`
		Lon    float64 `json:"lon"`
		Radius int     `json:"radius"`
	}
	list := []placeJSON{}
	for _, p := range places {
		list = append(list, placeJSON{p.GetString("name"), p.GetFloat("lat"), p.GetFloat("lon"), p.GetInt("radius")})
	}
	f, err := z.Create("places.json")
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(list); err != nil {
		return err
	}
	f, err = z.Create("README.txt")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, zipReadme); err != nil {
		return err
	}
	return z.Close()
}

// writeGPXByYear writes one GPX file per year, gpx/2026.gpx, in one pass.
func writeGPXByYear(app core.App, z *zip.Writer, user *core.Record, from, to time.Time) error {
	var w formats.Writer
	year := 0
	err := eachPoint(app, user.Id, from, to, func(p formats.Point) error {
		if p.At.Year() != year {
			if w != nil {
				if err := w.End(); err != nil {
					return err
				}
			}
			year = p.At.Year()
			f, err := z.Create(fmt.Sprintf("gpx/%d.gpx", year))
			if err != nil {
				return err
			}
			w, _ = formats.NewWriter("gpx", f, fmt.Sprintf("%s %d", displayName(user), year))
			if err := w.Begin(); err != nil {
				return err
			}
		}
		return w.Point(p)
	})
	if err == nil && w != nil {
		err = w.End()
	}
	return err
}

// writePoints writes a person's points in a range (zero times: all) to w.
func writePoints(app core.App, user string, from, to time.Time, w formats.Writer) error {
	if err := w.Begin(); err != nil {
		return err
	}
	if err := eachPoint(app, user, from, to, w.Point); err != nil {
		return err
	}
	return w.End()
}

// eachPoint calls fn for each of a person's points in a range, oldest first,
// reading them from the database one at a time.
func eachPoint(app core.App, user string, from, to time.Time, fn func(formats.Point) error) error {
	q := app.DB().Select("at", "lat", "lon", "accuracy", "altitude", "speed", "course", "battery", "source").
		From(points.Collection).Where(dbx.HashExp{"user": user}).OrderBy("at")
	if !from.IsZero() {
		start, _ := types.ParseDateTime(from.UTC())
		q.AndWhere(dbx.NewExp("at >= {:start}", dbx.Params{"start": start.String()}))
	}
	if !to.IsZero() {
		end, _ := types.ParseDateTime(to.UTC())
		q.AndWhere(dbx.NewExp("at < {:end}", dbx.Params{"end": end.String()}))
	}
	rows, err := q.Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r struct {
			At       string  `db:"at"`
			Lat      float64 `db:"lat"`
			Lon      float64 `db:"lon"`
			Accuracy float64 `db:"accuracy"`
			Altitude float64 `db:"altitude"`
			Speed    float64 `db:"speed"`
			Course   float64 `db:"course"`
			Battery  int     `db:"battery"`
			Source   string  `db:"source"`
		}
		if err := rows.ScanStruct(&r); err != nil {
			return err
		}
		at, err := types.ParseDateTime(r.At)
		if err != nil {
			continue
		}
		if err := fn(formats.Point{
			At: at.Time().UTC(), Lat: r.Lat, Lon: r.Lon, Accuracy: r.Accuracy, Altitude: r.Altitude,
			Speed: r.Speed, Course: r.Course, Battery: r.Battery, Source: r.Source,
		}); err != nil {
			return err
		}
	}
	return rows.Err()
}

const zipReadme = `Your Pusere history

points.geojson  Every point as GeoJSON (a FeatureCollection of points, longitude
                first). Properties: at (UTC time), accuracy (meters), altitude
                (meters), speed (km/h), course (degrees), battery (percent),
                source (owntracks: the phone; ask: shared on an Ask; google: an
                import from Google Timeline; pusere: an import of an export like
                this one). Pusere imports this file again (Your data > Import).
points.csv      The same points as a spreadsheet.
gpx/YEAR.gpx    One GPX track per year, for any map or GIS tool.
places.json     The household's named places (name, lat, lon, radius in meters).

Times are UTC. Coordinates are WGS 84 degrees.
`
