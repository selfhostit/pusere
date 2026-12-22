package app

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"

	"github.com/selfhostit/pusere/formats"
	"github.com/selfhostit/pusere/points"
	"github.com/selfhostit/pusere/push"
)

const (
	// maxImport is the largest file that can be uploaded
	maxImport = 2 << 30
	// importBatch is how many points are saved in one transaction
	importBatch = 1000
)

// Import: upload a Google Timeline export or a Pusere zip, see what's in it, then
// import it in the background. Each import can be undone. The file is kept in
// pb_data/imports only until it has been read.
func registerImports(app core.App) {
	work := &background{}
	app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		work.wait()
		return e.Next()
	})
	onServe(app, func(se *core.ServeEvent) {
		failInterrupted(se.App)
		auth := apis.RequireAuth("users")
		se.Router.POST("/api/app/imports", func(e *core.RequestEvent) error {
			return uploadImport(e, work)
		}).Bind(auth, apis.BodyLimit(maxImport))
		se.Router.POST("/api/app/imports/{id}/confirm", func(e *core.RequestEvent) error {
			return confirmImport(e, work)
		}).Bind(auth)
		se.Router.POST("/api/app/imports/{id}/cancel", cancelImport).Bind(auth)
		se.Router.POST("/api/app/imports/{id}/undo", undoImport).Bind(auth)
	})
}

// The reasons an import fails that aren't the file's format.
var (
	errNoLocations = errors.New("no locations in the file")
	errInterrupted = errors.New("server restarted during the import")
)

// background runs imports beside the server, and lets it wait for them before it
// closes its database.
type background struct{ wg sync.WaitGroup }

func (b *background) do(fn func()) {
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		fn()
	}()
}

func (b *background) wait() { b.wg.Wait() }

func importPath(app core.App, id string) string {
	return filepath.Join(app.DataDir(), "imports", id)
}

// uploadImport saves the uploaded file (the request body, its name in X-File-Name)
// and starts reading it for the preview.
func uploadImport(e *core.RequestEvent, work *background) error {
	col, err := e.App.FindCachedCollectionByNameOrId("imports")
	if err != nil {
		return e.InternalServerError("", err)
	}
	rec := core.NewRecord(col)
	rec.Set("user", e.Auth.Id)
	rec.Set("file_name", filepath.Base(strings.TrimSpace(e.Request.Header.Get("X-File-Name"))))
	rec.Set("status", "reading")
	if err := e.App.Save(rec); err != nil {
		return e.InternalServerError("", err)
	}

	path := importPath(e.App, rec.Id)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return e.InternalServerError("", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return e.InternalServerError("", err)
	}
	size, err := io.Copy(f, io.LimitReader(e.Request.Body, maxImport+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil || size == 0 || size > maxImport {
		os.Remove(path)
		e.App.Delete(rec)
		return e.BadRequestError("Could not receive the file. Files up to 2 GB can be imported.", nil)
	}
	rec.Set("size", size)
	if err := e.App.Save(rec); err != nil {
		return e.InternalServerError("", err)
	}
	app, id := e.App, rec.Id
	work.do(func() { previewImport(app, id) })
	return e.JSON(http.StatusOK, rec)
}

// previewImport counts what the file holds, without saving anything.
func previewImport(app core.App, id string) {
	rec, err := app.FindRecordById("imports", id)
	if err != nil {
		return
	}
	var nPoints, nVisits int
	var first, last time.Time
	see := func(t time.Time) {
		if first.IsZero() || t.Before(first) {
			first = t
		}
		if t.After(last) {
			last = t
		}
	}
	format, err := readImportFile(app, id, func(it formats.Item) error {
		if it.Point != nil {
			nPoints++
			see(it.Point.At)
		}
		if it.Visit != nil {
			nVisits++
			see(it.Visit.From)
		}
		return nil
	})
	if err == nil && nPoints+nVisits == 0 {
		err = errNoLocations
	}
	if err != nil {
		failImport(app, rec, err)
		return
	}
	rec.Set("format", format)
	rec.Set("points", nPoints)
	rec.Set("visits", nVisits)
	rec.Set("first", first)
	rec.Set("last", last)
	rec.Set("status", "preview")
	if err := app.Save(rec); err != nil {
		app.Logger().Error("Could not save an import preview", "error", err)
	}
}

func readImportFile(app core.App, id string, fn func(formats.Item) error) (string, error) {
	f, err := os.Open(importPath(app, id))
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	return formats.ReadImport(f, info.Size(), fn)
}

// failImport records why an import failed, in words for the person, and drops the file.
func failImport(app core.App, rec *core.Record, err error) {
	msg := "Could not import this file: " + err.Error()
	switch {
	case errors.Is(err, formats.ErrUnknownFile):
		msg = "This isn't a Google Timeline export or a Pusere export."
	case errors.Is(err, errNoLocations):
		msg = "There are no locations in this file."
	case errors.Is(err, errInterrupted):
		msg = "The server restarted during the import. Undo it and import the file again."
	}
	if len(msg) > 500 {
		msg = msg[:500]
	}
	rec.Set("status", "failed")
	rec.Set("error", msg)
	if err := app.Save(rec); err != nil {
		app.Logger().Error("Could not save a failed import", "error", err)
	}
	os.Remove(importPath(app, rec.Id))
}

// ownImport is the signed-in person's import with the id in the path.
func ownImport(e *core.RequestEvent) (*core.Record, error) {
	rec, err := e.App.FindRecordById("imports", e.Request.PathValue("id"))
	if err != nil || rec.GetString("user") != e.Auth.Id {
		return nil, e.NotFoundError("This import isn't yours.", nil)
	}
	return rec, nil
}

// confirmImport imports a previewed file in the background.
func confirmImport(e *core.RequestEvent, work *background) error {
	rec, err := ownImport(e)
	if err != nil {
		return err
	}
	if rec.GetString("status") != "preview" {
		return e.Error(http.StatusConflict, "This import isn't waiting to start.", nil)
	}
	rec.Set("status", "running")
	rec.Set("progress", 0)
	if err := e.App.Save(rec); err != nil {
		return e.InternalServerError("", err)
	}
	app, id := e.App, rec.Id
	work.do(func() { runImport(app, id) })
	return e.JSON(http.StatusOK, rec)
}

// runImport saves what the file holds: points in batches (skipping any already
// stored), and the visits it names as stays. Progress is saved as it goes.
func runImport(app core.App, id string) {
	rec, err := app.FindRecordById("imports", id)
	if err != nil {
		return
	}
	user := rec.GetString("user")
	total := rec.GetInt("points") + rec.GetInt("visits")
	stays, err := app.FindCachedCollectionByNameOrId("stays")
	if err != nil {
		failImport(app, rec, err)
		return
	}
	var batch []points.Point
	seen, addedPoints, addedVisits := 0, 0, 0
	flush := func() error {
		n, err := points.SaveBatch(app, batch)
		addedPoints += n
		batch = batch[:0]
		if err != nil {
			return err
		}
		if total > 0 {
			rec.Set("progress", seen*100/total)
		}
		return app.Save(rec)
	}
	_, err = readImportFile(app, id, func(it formats.Item) error {
		seen++
		if p := it.Point; p != nil {
			source := p.Source
			if source != points.SourcePusere && source != points.SourceGoogle {
				source = points.SourcePusere // a point from a Pusere export
			}
			batch = append(batch, points.Point{
				User: user, At: p.At, Lat: p.Lat, Lon: p.Lon, Accuracy: p.Accuracy, Altitude: p.Altitude,
				Speed: p.Speed, Course: p.Course, Battery: p.Battery, Source: source, Import: id,
			})
			if len(batch) >= importBatch {
				return flush()
			}
			return nil
		}
		added, err := saveVisit(app, stays, user, id, it.Visit)
		if added {
			addedVisits++
		}
		return err
	})
	if err == nil {
		err = flush()
	}
	rec.Set("added_points", addedPoints)
	rec.Set("added_visits", addedVisits)
	if err != nil {
		failImport(app, rec, err)
		return
	}
	rec.Set("status", "done")
	rec.Set("progress", 100)
	if err := app.Save(rec); err != nil {
		app.Logger().Error("Could not save a finished import", "error", err)
	}
	os.Remove(importPath(app, id))
	push.ToUser(app, user, push.Message{Title: "Your import is done", URL: "/#/settings", Tag: "import-" + id})
}

// saveVisit stores a visit as a stay, unless the person has one starting then.
func saveVisit(app core.App, stays *core.Collection, user, importID string, v *formats.Visit) (bool, error) {
	from, err := types.ParseDateTime(v.From.Truncate(time.Second))
	if err != nil {
		return false, nil
	}
	var exists int
	if err := app.DB().Select("count(*)").From("stays").
		Where(dbx.HashExp{"user": user, "from": from.String()}).Row(&exists); err != nil {
		return false, err
	}
	if exists > 0 {
		return false, nil
	}
	s := core.NewRecord(stays)
	s.Set("user", user)
	s.Set("name", v.Name)
	s.Set("address", v.Address)
	s.Set("lat", v.Lat)
	s.Set("lon", v.Lon)
	s.Set("from", from)
	s.Set("to", v.To.Truncate(time.Second))
	s.Set("import", importID)
	return true, app.Save(s)
}

// imported reports whether an import got as far as saving: then it can only be
// undone, never cancelled, so nothing it added is left without a way back.
func imported(rec *core.Record) bool {
	switch rec.GetString("status") {
	case "running", "done", "undone":
		return true
	case "failed":
		return rec.GetInt("points")+rec.GetInt("visits") > 0 // it failed after the preview
	}
	return false
}

// cancelImport drops an upload that wasn't imported.
func cancelImport(e *core.RequestEvent) error {
	rec, err := ownImport(e)
	if err != nil {
		return err
	}
	if s := rec.GetString("status"); (s != "preview" && s != "failed") || imported(rec) {
		return e.Error(http.StatusConflict, "This import can't be cancelled; undo it instead.", nil)
	}
	os.Remove(importPath(e.App, rec.Id))
	if err := e.App.Delete(rec); err != nil {
		return e.InternalServerError("", err)
	}
	return e.NoContent(http.StatusNoContent)
}

// undoImport deletes exactly the points and stays an import added.
func undoImport(e *core.RequestEvent) error {
	rec, err := ownImport(e)
	if err != nil {
		return err
	}
	if s := rec.GetString("status"); (s != "done" && s != "failed") || !imported(rec) {
		return e.Error(http.StatusConflict, "Only an import that saved something can be undone.", nil)
	}
	if _, err := points.DeleteImport(e.App, e.Auth.Id, rec.Id); err != nil {
		return e.InternalServerError("", err)
	}
	if _, err := e.App.DB().Delete("stays", dbx.HashExp{"user": e.Auth.Id, "import": rec.Id}).Execute(); err != nil {
		return e.InternalServerError("", err)
	}
	rec.Set("status", "undone")
	if err := e.App.Save(rec); err != nil {
		return e.InternalServerError("", err)
	}
	return e.JSON(http.StatusOK, rec)
}

// failInterrupted marks the imports that were going when the server stopped.
func failInterrupted(app core.App) {
	recs, err := app.FindAllRecords("imports", dbx.In("status", "reading", "running"))
	if err != nil {
		return
	}
	for _, rec := range recs {
		failImport(app, rec, errInterrupted)
	}
}
