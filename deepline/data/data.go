// Package data embeds the game's content definitions. All species, locations
// and equipment live in JSON so that gameplay code stays free of content.
package data

import _ "embed"

//go:embed species.json
var Species []byte

//go:embed locations.json
var Locations []byte

//go:embed equipment.json
var Equipment []byte

//go:embed world.json
var World []byte

//go:embed quests.json
var Quests []byte

//go:embed leviathans.json
var Leviathans []byte

//go:embed crafting.json
var Crafting []byte
