package app

import (
	"os"
	"path/filepath"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// The map is served by Pusere itself, from the files deploy/get-map.sh puts in
// pb_data/maps: the tiles (read in pieces with HTTP range requests), fonts and icons.
// It holds no one's data, and the app is only reachable on the tailnet.
func registerMaps(app core.App) {
	onServe(app, func(se *core.ServeEvent) {
		dir := filepath.Join(se.App.DataDir(), "maps")
		se.Router.GET("/maps/{path...}", apis.Static(os.DirFS(dir), false))
	})
}
