package main

import (
	"log"
	"strings"
	"time"

	"easydict-linux/internal/assets"
	"easydict-linux/internal/config"
	"github.com/egoist/mygo"
)

func (a *Application) translationWindowFocused() bool {
	a.mu.Lock()
	win := a.selectionWindow
	a.mu.Unlock()
	return a.window.IsFocused() || (win != nil && win.IsFocused())
}

func (a *Application) showSelectionTranslation(text string, point mygo.Point) {
	var win *mygo.Window
	mygo.RunOnMain(func() {
		if a.selectionWindow == nil {
			popup := mygo.NewWindow(mygo.WindowOptions{
				Title: "Easydict 划词翻译", Width: 480, Height: 360,
				MinWidth: 420, MinHeight: 280, Panel: true, Hidden: true,
			})
			a.mu.Lock()
			a.selectionWindow = popup
			a.mu.Unlock()
			off := popup.OnClose(func(e *mygo.CloseEvent) {
				e.PreventDefault()
				popup.Hide()
			})
			mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { off() })
			// Remember user resizes of the popup so they survive re-shows
			// and restarts, same deal as the main window.
			var selSaveTimer *time.Timer
			selSave := func() {
				w, h := popup.Size()
				if w < 420 || h < 280 {
					return
				}
				cfg := config.Get()
				if cfg.SelWidth == w && cfg.SelHeight == h {
					return
				}
				cfg.Update(func(c *config.Config) {
					c.SelWidth = w
					c.SelHeight = h
				})
			}
			popup.OnResize(func() {
				if selSaveTimer != nil {
					selSaveTimer.Stop()
				}
				selSaveTimer = time.AfterFunc(350*time.Millisecond, selSave)
			})
			popup.OnHide(selSave)
			// Reuse the same controls, without querying the clipboard on popup startup.
			html := strings.Replace(assets.GetHTML(), "<head>", "<head><script>window.__easydict_selection_window = true;</script>", 1)
			popup.Page().LoadHTML(html, "")
		}
		display := mygo.Screen.DisplayNearestPoint(point)
		area := display.WorkArea
		if area.Width <= 0 || area.Height <= 0 {
			area = display.Bounds
		}
		bounds := selectionWindowBounds(point, area)
		win = a.selectionWindow
		// Keep the user's size instead of slamming back to 480x360.
		cw, ch := win.Size()
		cfgW, cfgH := config.Get().SelWidth, config.Get().SelHeight
		if cfgW >= 420 && cfgH >= 280 {
			bounds.Width, bounds.Height = cfgW, cfgH
		} else if cw >= 420 && ch >= 280 && (cw != 480 || ch != 360) {
			bounds.Width, bounds.Height = cw, ch
		}
		bounds.Width = min(bounds.Width, max(1, area.Width-24))
		bounds.Height = min(bounds.Height, max(1, area.Height-24))
		if bounds.X+bounds.Width > area.X+area.Width-12 {
			bounds.X = point.X - bounds.Width - 12
		}
		if bounds.Y+bounds.Height > area.Y+area.Height-12 {
			bounds.Y = point.Y - bounds.Height - 12
		}
		bounds.X = max(area.X+12, min(bounds.X, area.X+area.Width-bounds.Width-12))
		bounds.Y = max(area.Y+12, min(bounds.Y, area.Y+area.Height-bounds.Height-12))
		win.SetBounds(bounds)
		// Keep the source selection active; the popup takes input when clicked.
		win.ShowInactive()
	})
	a.deliverQuery(win, text)
}

// fitSelectionPopup grows/shrinks the selection popup height so the result
// cards fit without scrolling; the width stays as the user left it.
func (a *Application) fitSelectionPopup(height int) {
	log.Printf("fitSelectionPopup height=%d", height)
	mygo.RunOnMain(func() {
		a.mu.Lock()
		win := a.selectionWindow
		a.mu.Unlock()
		if win == nil || !win.IsVisible() {
			return
		}
		b := win.Bounds()
		h := height
		if h < 280 {
			h = 280
		}
		display := mygo.Screen.DisplayNearestPoint(mygo.Point{X: b.X, Y: b.Y})
		area := display.WorkArea
		if area.Width <= 0 || area.Height <= 0 {
			area = display.Bounds
		}
		if area.Height > 0 && h > area.Height-24 {
			h = area.Height - 24
		}
		if h == b.Height {
			return
		}
		win.SetBounds(mygo.Rectangle{X: b.X, Y: b.Y, Width: b.Width, Height: h})
	})
}

func selectionWindowBounds(point mygo.Point, area mygo.Rectangle) mygo.Rectangle {
	const gap = 12
	r := mygo.Rectangle{X: point.X + gap, Y: point.Y + gap, Width: 480, Height: 360}
	if area.Width <= 0 || area.Height <= 0 {
		return r
	}
	r.Width = min(r.Width, max(1, area.Width-2*gap))
	r.Height = min(r.Height, max(1, area.Height-2*gap))
	if r.X+r.Width > area.X+area.Width-gap {
		r.X = point.X - r.Width - gap
	}
	if r.Y+r.Height > area.Y+area.Height-gap {
		r.Y = point.Y - r.Height - gap
	}
	r.X = max(area.X+gap, min(r.X, area.X+area.Width-r.Width-gap))
	r.Y = max(area.Y+gap, min(r.Y, area.Y+area.Height-r.Height-gap))
	return r
}
