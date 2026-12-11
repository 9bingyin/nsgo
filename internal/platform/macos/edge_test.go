//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A soft edge shows only over content scrolled under its bars, as
// AppKit's does, and over a see-through background fades the content
// rather than tinting it.
func TestEdgesShowOverContentScrolledUnder(t *testing.T) {
	onMain(func() {
		loadAppKit()
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		defer func() { s.closed = true }()
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		defer s.forgetScroll(v)
		s.views = []*view{nil, v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}
		v.sc.content = driver.Size{Width: 100, Height: 1000}
		v.sc.ticking = true
		layer := objc.ID(apple.Msg(v.content, selLayer))
		defer apple.ForgetHolder(layer)
		var c driver.ScrollConfig
		c.Edges[driver.SideTop] = driver.ScrollEdge{Effect: driver.EdgeEffectSoft, Extent: 40}
		v.configureScroll(&c)
		top := &v.sc.edges[driver.SideTop]
		if top.holder == 0 {
			t.Fatal("no effect at the top")
		}
		check := func(what string, shown bool, k float32, fades bool) {
			t.Helper()
			if hidden := objc.Send[bool](top.holder, sel("isHidden")); hidden == shown {
				t.Errorf("%s: effect hidden %v, want %v", what, hidden, !shown)
			}
			if top.shown != k {
				t.Errorf("%s: strength %v, want %v", what, top.shown, k)
			}
			if m := layer.Send(sel("mask")); (m != 0) != fades {
				t.Errorf("%s: content masked %v, want %v", what, m != 0, fades)
			}
		}
		check("at rest", false, 0, false)
		v.scrollTo(driver.Point{Y: driver.SoftEdgeTail / 2}, false)
		check("half under", true, 0.5, true)
		v.scrollTo(driver.Point{Y: 300}, false)
		check("well under", true, 1, true)
		v.commit()
		if f := objc.Send[apple.CGRect](layer.Send(sel("mask")), sel("frame")); f != v.contentBounds() {
			t.Errorf("committed: fade over %v, want the viewport %v", f, v.contentBounds())
		}
		v.scrollTo(driver.Point{}, false)
		check("back at rest", false, 0, false)

		c.Edges[driver.SideTop].Tint = driver.RGB(0xf0f0f0)
		v.configureScroll(&c)
		v.scrollTo(driver.Point{Y: 300}, false)
		check("over an opaque background", true, 1, false)
	})
}
