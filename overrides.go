package bulma

import (
	"embed"
	"io/fs"
)

//go:embed overrides
var embeddedOverrides embed.FS

// Overrides returns this theme's versions of module pages, in Bulma's markup,
// laid out as "<namespace>/<file>". A page not here is the module's own.
//
// Each is a copy that can fall behind its module; the tests compare them with
// the originals.
func Overrides() fs.FS {
	sub, err := fs.Sub(embeddedOverrides, "overrides")
	if err != nil {
		// Unreachable: the embed directive names the directory.
		panic("bulma: embedded override directory is missing: " + err.Error())
	}
	return sub
}
