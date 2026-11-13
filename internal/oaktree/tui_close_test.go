package oaktree

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestDashboardCloseKeepsNearbyFallbackPreference(t *testing.T) {
	for _, selected := range []int{0, 1} {
		svc, runner, target := newCloseFixture(t)
		model := NewDashboardModel(svc, Config{})
		next := Session{ID: "next", TmuxSessionName: "oak-next"}
		model.sessions = []Session{target, next}
		if selected == 1 {
			model.sessions = []Session{next, target}
		}
		model.selected = selected
		updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Code: 'x', Text: "x"}))
		model = updated.(DashboardModel)
		updated, command := model.Update(tea.KeyPressMsg(tea.Key{Code: 'y', Text: "y"}))
		model = updated.(DashboardModel)
		if command == nil || !model.closing {
			t.Fatal("confirmation did not start close")
		}
		result := command().(closeResultMsg)
		if result.err != nil {
			t.Fatal(result.err)
		}
		if runner.clients[runner.identities[0]] != "$2" {
			t.Fatal("dashboard neighbor preference was not preserved")
		}
		updated, _ = model.Update(result)
		model = updated.(DashboardModel)
		if model.closing || model.err != nil || model.status != "session closed" {
			t.Fatalf("close result state: closing=%v, err=%v, status=%q", model.closing, model.err, model.status)
		}
	}
}

func TestDashboardCloseShowsSafeRefusal(t *testing.T) {
	svc, runner, target := newCloseFixture(t)
	delete(runner.sessions, "$2")
	delete(runner.sessions, "$3")
	model := NewDashboardModel(svc, Config{})
	model.sessions, model.closing = []Session{target}, true
	result := model.closeCmd(target, "")().(closeResultMsg)
	if result.err == nil {
		t.Fatal("close unexpectedly succeeded")
	}
	updated, _ := model.Update(result)
	model = updated.(DashboardModel)
	if model.closing || model.err == nil || model.status != "close failed" {
		t.Fatalf("close refusal state: closing=%v, err=%v, status=%q", model.closing, model.err, model.status)
	}
	if _, err := svc.Store.LoadSession(target.ID); err != nil {
		t.Fatal("refused session removed from store")
	}
}
