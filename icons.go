// Package icons provides helpers for using SVG icon packs with MyGo.
package icons

import "github.com/egoist/mygo/ui"

// Icon parses an SVG icon string into a MyGo SVG.
// The SVG string is typically a const from a pack subpackage (e.g. icons/vsc).
// Parsing is not cached; store the result if you need to reuse it.
func Icon(src string) *ui.SVG {
	return ui.MustParseSVG([]byte(src))
}
