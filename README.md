# mygo-icons

Icon packs for [MyGo](https://github.com/egoist/mygo) (Go desktop apps with native UI).

## Install

```bash
go get github.com/oSethoum/mygo-icons@v0.4.0
```

Requires MyGo `v1.0.0` line (tested with `github.com/egoist/mygo v1.0.0-beta.4`).

## Usage

Icon packs as plain SVG string constants, with a small helper to use them in MyGo's native UI.

Packs (17): `ai`, `bs`, `bi`, `fi`, `fa`, `hi`, `im`, `io`, `ri`, `si`, `ti`, `vs`, `wi`, `cg`, `tb`, `oc`, `md` (35,791 icons total).

Import the root package for the `Icon` helper, and import pack packages directly from the module root.

Each icon is exported as a `const` SVG string (e.g. `tb.TbBrandSolidjs`). This keeps unused icons from being compiled into your binary (Go dead-code elimination drops unreferenced consts/functions; only the packs you import are linked).

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/style"
	s "github.com/egoist/mygo/ui/style/props"

	"github.com/oSethoum/mygo-icons"
	"github.com/oSethoum/mygo-icons/tb"
)

func view() {
	ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Icon(icons.Icon(tb.TbBrandSolidjs)).Style(s.FontSize(48), s.TextColor(style.RGB(44, 79, 124)))
		ui.Text("Hello from MyGo")
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Icons", Content: ui.View(view)})
	})
	_ = mygo.App.Run()
}
```

`icons.Icon` parses the SVG each call (not cached). If you reuse an icon, cache the result yourself:

```go
var brand = icons.Icon(tb.TbBrandSolidjs) // parsed once
```

## License

The code in this repository is MIT. Icon packs retain their upstream licenses.
