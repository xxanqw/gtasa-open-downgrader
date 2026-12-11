//go:build !launcher

// Package assets provides application artwork and access to the platform patch engine.
package assets

import _ "embed"

//go:embed icon.png
var Icon []byte

//go:embed splash.png
var Splash []byte

//go:embed rockstar-launcher-dusk.jpg
var RockstarLauncherDusk []byte

//go:embed steam-launcher-icon.png
var SteamLauncherIcon []byte

//go:embed samp.png
var SAMPClientIcon []byte

//go:embed openmp.png
var OpenMPClientIcon []byte

//go:embed mta.png
var MTAClientIcon []byte

//go:embed samp-drive-guide.png
var SAMPDriveGuide []byte
