//go:build gui && !windows

package main

// instance is the single-instance guard. It exists on Windows only, where the
// window hides to the notification area.
type instance struct{}

func claimInstance(configPath string) (inst *instance, already bool) { return nil, false }

func (i *instance) onWake(fn func()) {}
