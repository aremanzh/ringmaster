//go:build gui && windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"golang.org/x/sys/windows"
)

// instance makes the app single-instance per config file. Closing the window
// only hides it, so starting the app again is how people get it back: the
// second copy must wake the first one, not start the same tasks twice.
//
// It is a named Windows event. The first copy creates it and waits on it;
// a later copy finds it already there, signals it and exits.
type instance struct {
	event windows.Handle
}

// claimInstance returns already=true when another copy runs the same config
// file; that copy has then been told to show its window. If the event cannot
// be created at all the app starts normally, without the guarantee.
func claimInstance(configPath string) (inst *instance, already bool) {
	sum := sha256.Sum256([]byte(strings.ToLower(configPath)))
	name, err := windows.UTF16PtrFromString(`Local\ringmaster-gui-` + hex.EncodeToString(sum[:8]))
	if err != nil {
		return nil, false
	}
	h, err := windows.CreateEvent(nil, 0, 0, name) // auto-reset, not signalled
	if err == windows.ERROR_ALREADY_EXISTS {
		windows.SetEvent(h)
		windows.CloseHandle(h)
		return nil, true
	}
	if err != nil {
		return nil, false
	}
	return &instance{event: h}, false
}

// onWake calls fn every time another copy of the app is started. The event
// stays signalled until it is waited on, so a wake that arrives before this
// is called is not lost.
func (i *instance) onWake(fn func()) {
	if i == nil {
		return
	}
	go func() {
		for {
			if _, err := windows.WaitForSingleObject(i.event, windows.INFINITE); err != nil {
				return
			}
			fn()
		}
	}()
}
