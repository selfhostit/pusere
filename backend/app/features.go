package app

import "github.com/pocketbase/pocketbase/core"

// features are Pusere's modules, each in its own file here with its own migrations
// and its own folder in web/src/features (see CLAUDE.md). Each adds its routes on
// serve; removing a feature removes its line.
var features = []func(se *core.ServeEvent){
	registerOwnTracks, // phones report through OwnTracks
	registerMaps,      // the map, served from pb_data/maps
}
