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

// Shift+F10 opens a focused field's context menu on Windows and Linux, as their fields do, at the field's bottom-start corner; macOS has no such key.
func TestShiftF10OpensAFocusedFieldsContextMenu(t *testing.T) {
	for system, want := range map[core.OS]int{core.OSWindows: 1, core.OSLinux: 1, core.OSMacOS: 0} {
		t.Run(string(system), func(t *testing.T) {
			var menus []core.ContextMenuEvent
			app := Start(t, func(*core.Scope) core.Node {
				return core.View{Children: []core.Node{core.Input{TestID: "field", Style: core.Style{Width: core.Pt(200), Height: core.Pt(30)},
					OnContextMenu: func(e core.ContextMenuEvent) { menus = append(menus, e) }}}}
			}, Environment(driver.Environment{OS: system, Idiom: core.IdiomDesktop}))
			app.Focus("id:field")
			app.Key("shift+f10")
			if len(menus) != want {
				t.Fatalf("Shift+F10 opened %d context menus, want %d", len(menus), want)
			}
			if want == 1 && (menus[0].Position != core.Point{Y: 30} || !menus[0].Modifiers.Shift) {
				t.Errorf("the menu opened with %+v, want at the field's bottom-start with Shift", menus[0])
			}
			app.Key("f10")
			if len(menus) != want {
				t.Errorf("F10 alone opened a context menu")
			}
		})
	}
}
