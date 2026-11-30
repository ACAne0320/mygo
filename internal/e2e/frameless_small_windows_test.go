//go:build windows

package e2e

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TestFramelessWindowSmallerThanCaption opens frameless windows without a
// shadow, a panel and not, smaller than the caption Windows keeps an
// overlapped window large enough for, 136 by 39 at 100%: they take the
// size they ask for, and the size they are given after. A shadow gives
// the window its caption back, and the size it keeps for it.
func TestFramelessWindowSmallerThanCaption(t *testing.T) {
	for _, panel := range []bool{false, true} {
		w := newWindow(t, mygo.WindowOptions{Panel: panel, Frameless: true, Transparent: true, DisableShadow: true, DisableResize: true,
			X: 100, Y: 100, Width: 32, Height: 32, UseContentSize: true, Content: ui.View(func(c *ui.Context) {
				c.Root().Background(ui.Transparent)
				ui.Box(c).Fill().Radius(16).Background(ui.RGB(220, 40, 40))
			})})
		eventually(t, "the window shown", w.IsVisible)
		eventually(t, "a window of 32 by 32", func() bool { b := w.Bounds(); return b.Width == 32 && b.Height == 32 })
		w.SetSize(24, 20)
		eventually(t, "a window of 24 by 20", func() bool { b := w.Bounds(); return b.Width == 24 && b.Height == 20 })
		if !panel {
			w.SetHasShadow(true)
			w.SetSize(30, 30)
			eventually(t, "the caption's size back", func() bool { b := w.Bounds(); return b.Width > 30 && b.Height > 30 })
		}
		w.Destroy()
	}
}
