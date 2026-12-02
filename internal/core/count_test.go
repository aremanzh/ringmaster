package core

import (
	"testing"

	"github.com/aremanzh/ringmaster/internal/supervisor"
)

func TestCount(t *testing.T) {
	projects := []ProjectView{
		{ID: "shop", Tasks: []TaskView{
			{ID: "serve", Status: supervisor.StatusRunning},
			{ID: "vite", Status: supervisor.StatusStarting, StartError: "left over from the last attempt"},
			{ID: "db", Status: supervisor.StatusRunning, External: true},
		}},
		{ID: "blog", Tasks: []TaskView{
			{ID: "serve", Status: supervisor.StatusFailed},
			{ID: "queue", Status: supervisor.StatusStopped, StartError: "port 8101 is in use"},
			{ID: "cron", Status: supervisor.StatusStopped},
		}},
	}
	got := Count(projects)
	if want := (Counts{Tasks: 5, Running: 1, Failed: 2}); got != want {
		t.Fatalf("Count = %+v, want %+v", got, want)
	}
	if s, want := got.String(), "1 of 5 tasks running, 2 failed"; s != want {
		t.Errorf("String = %q, want %q", s, want)
	}
	if s, want := (Counts{Tasks: 3, Running: 3}).String(), "3 of 3 tasks running"; s != want {
		t.Errorf("String = %q, want %q", s, want)
	}
	if s, want := Count(nil).String(), "no tasks yet"; s != want {
		t.Errorf("String = %q, want %q", s, want)
	}
}
