package app

import "github.com/pocketbase/pocketbase/core"

// features are Pusere's modules, each in its own file here with its own migrations
// and its own folder in web/src/features (see CLAUDE.md). Each adds its routes,
// hooks and jobs to the app; removing a feature removes its line.
var features = []func(app core.App){
	registerOwnTracks, // phones report through OwnTracks
	registerMaps,      // the map, served from pb_data/maps
	registerAsks,      // Ask: a fresh location, shared with one tap
	registerPrivacy,   // delete your history, and keep it only as long as you choose
	registerHistory,   // your days, places, and Ask for a day
	registerExport,    // your history as GPX, GeoJSON, CSV or one zip
	registerImports,   // Google Timeline and Pusere imports, undoable
}

// onServe adds routes when the server starts.
func onServe(app core.App, add func(se *core.ServeEvent)) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		add(se)
		return se.Next()
	})
}
