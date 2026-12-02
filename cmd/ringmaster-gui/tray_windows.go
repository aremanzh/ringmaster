//go:build gui && windows

package main

import (
	"runtime"
	"time"

	"fyne.io/systray"
	"github.com/aremanzh/ringmaster/assets"
	"github.com/aremanzh/ringmaster/internal/core"
)

// startTray puts the Ringmaster icon in the notification area. From then on
// closing the window hides it there and the tasks keep running (see
// App.beforeClose). A click on the icon brings the window back; a right
// click opens a menu.
func (a *App) startTray() {
	go func() {
		// The icon's hidden window and the loop that reads its messages must
		// be on one OS thread, and not on the window's.
		runtime.LockOSThread()
		systray.Run(a.trayReady, nil)
	}()
}

func (a *App) stopTray() {
	if a.trayOn.Load() {
		systray.Quit() // removes the icon; without this it lingers until the pointer passes over it
	}
}

// trayReady builds the menu. The library waits for it to return before it
// shows the menu, so the clicks are handled on a goroutine of their own.
func (a *App) trayReady() {
	systray.SetIcon(assets.Icon)
	systray.SetTooltip("Ringmaster")
	systray.SetOnTapped(a.showWindow)

	open := systray.AddMenuItem("Open Ringmaster", "")
	systray.AddSeparator()
	startAll := systray.AddMenuItem("Start all projects", "")
	stopAll := systray.AddMenuItem("Stop all projects", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit and stop all tasks", "")

	a.trayOn.Store(true)
	go a.trayTooltip()
	go func() {
		for {
			select {
			case <-open.ClickedCh:
				a.showWindow()
			case <-startAll.ClickedCh:
				a.allProjects("start")
			case <-stopAll.ClickedCh:
				a.allProjects("stop")
			case <-quit.ClickedCh:
				a.quit()
			case <-a.done:
				return
			}
		}
	}()
}

// trayTooltip keeps the icon's tooltip current: "Ringmaster: 7 of 11 tasks
// running, 1 failed". Status changes come in bursts, so it waits for a pause.
func (a *App) trayTooltip() {
	events, cancel := a.eng.SubscribeEvents()
	defer cancel()
	set := func() { systray.SetTooltip("Ringmaster: " + core.Count(a.eng.Status()).String()) }
	set()
	pause := time.NewTimer(time.Hour)
	pause.Stop()
	for {
		select {
		case _, ok := <-events:
			if !ok {
				return
			}
			pause.Reset(400 * time.Millisecond)
		case <-pause.C:
			set()
		case <-a.done:
			return
		}
	}
}
