//go:build gui && !windows

package main

// The notification-area icon is Windows only: elsewhere the tray library
// needs the main thread, which belongs to the window.
func (a *App) startTray() {}

func (a *App) stopTray() {}
