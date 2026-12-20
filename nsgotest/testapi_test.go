package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A right click outside an open overlay that closes on presses outside closes it and still reaches the view under it, as the desktops and the browser report a secondary press outside before the context menu.
func TestARightClickOutsideAnOpenOverlayClosesIt(t *testing.T) {
	for _, step := range []string{"RightClick", "RightClickAt"} {
		t.Run(step, func(t *testing.T) {
			var menus int
			app := Start(t, func(cx *core.Scope) core.Node {
				open := core.NewSignal(cx, true)
				var anchor core.Ref
				return core.View{Children: []core.Node{
					core.View{Ref: &anchor, Style: core.Style{Width: core.Pt(60), Height: core.Pt(20)}},
					core.View{TestID: "page", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
						OnContextMenu: func(core.ContextMenuEvent) { menus++ }},
					core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
						return core.Overlay{Anchor: &anchor, Placement: core.PlaceBottom, TestID: "menu",
							Style:          core.Style{Width: core.Pt(80), Height: core.Pt(30)},
							OnPressOutside: func(core.Point) { open.Set(false) },
							Children:       []core.Node{core.Text{Content: "Copy"}}}
					}},
				}}
			}, Environment(driver.Environment{OS: core.OSMacOS}))
			if !app.Exists("id:menu") {
				t.Fatal("the menu is not open")
			}
			if step == "RightClick" {
				app.RightClick("id:page")
			} else {
				app.RightClickAt("id:page", driver.Point{X: 150, Y: 80})
			}
			if app.Exists("id:menu") {
				t.Error("the menu stayed open after a right click outside it")
			}
			if menus != 1 {
				t.Errorf("the page heard %d context menus, want 1", menus)
			}
		})
	}
}
