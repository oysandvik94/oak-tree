package oaktree

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestCampfireSelectionAndDraftSurviveRefreshAndResize(t *testing.T) {
	store, session, identity := officeQuestionFixture(t)
	session.Name = "Fix retries"
	now := time.Now().UTC()
	model := NewDashboardModel(NewService(Paths{StateDir: store.StateDir}, store, &stubRunner{}), Config{})
	model.kanbanView, model.width, model.height = true, 150, 26
	model.sessions = []Session{session}
	want := CampfireMessage{At: now.Add(-time.Minute), Kind: "discovery", Message: "The original full update", SourceSessionID: session.ID, AgentRole: identity.Role, RunID: strings.Repeat("a", 48)}
	for i := range 30 {
		model.campfire = append(model.campfire, CampfireMessage{At: now.Add(time.Duration(i) * time.Second), Kind: "aside", Message: fmt.Sprintf("A newer post %d", i)})
	}
	model.campfire = append(model.campfire, want)
	apply := func(msg tea.Msg) tea.Cmd {
		m, cmd := model.Update(msg)
		model = m.(DashboardModel)
		return cmd
	}
	apply(tea.KeyPressMsg(tea.Key{Code: ']', Text: "]"}))
	apply(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd}))
	if !model.campfireFocused || !strings.Contains(ansi.Strip(model.View().Content), want.Message) {
		t.Fatal("old post was not selectable and scrolled into view")
	}
	feed := append([]CampfireMessage{{At: now.Add(time.Minute), Kind: "tests", Message: "Newest post"}}, model.campfire...)
	apply(agentStatusRefreshMsg{sessions: []Session{session}, campfire: feed})
	apply(tea.KeyPressMsg(tea.Key{Code: 'r', Text: "r"}))
	if model.mode != modeCampfireReply || model.campfireReply.post == nil || model.campfireReply.post.Message != want.Message {
		t.Fatal("refresh retargeted the selected Campfire post")
	}
	apply(campfireTargetMsg{post: model.campfireReply.post, target: campfireTarget{path: "fake"}})
	model.campfireReply.input.SetValue("Use the narrower fix.")
	apply(agentStatusRefreshMsg{sessions: []Session{session}, campfire: feed[:1]})
	apply(tea.WindowSizeMsg{Width: 90, Height: 24})
	view := ansi.Strip(model.View().Content)
	for _, text := range []string{"Fix retries", "architect", want.Message, "Use the narrower fix.", "Send steer", "Back"} {
		if !strings.Contains(view, text) {
			t.Fatalf("resized composer missing %q", text)
		}
	}
	if lipgloss.Width(view) > model.width || lipgloss.Height(view) > model.height {
		t.Fatal("composer overflowed the window")
	}
	if cmd := apply(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})); cmd == nil || !model.campfireReply.sending {
		t.Fatal("Enter did not attempt the steer")
	}
	if cmd := apply(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})); cmd != nil {
		t.Fatal("repeated Enter sent a second request")
	}
	apply(campfireSteerMsg{err: errCampfireReplyUnconfirmed})
	if model.campfireReply.input.Value() != "Use the narrower fix." || !strings.Contains(model.View().Content, "not retried") {
		t.Fatal("unconfirmed steer did not preserve the draft and surface the error")
	}
	if cmd := apply(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})); cmd != nil {
		t.Fatal("unconfirmed steer allowed an accidental duplicate")
	}
	apply(tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc}))
	if model.mode != modeDashboard || model.campfireFocused || strings.Contains(model.View().Content, "Campfire") {
		t.Fatal("Esc did not return to the narrow board")
	}
}

func TestCampfireTypingIsScopedAnimatedAndCleared(t *testing.T) {
	store, session, identity := officeQuestionFixture(t)
	session.RightPaneID = identity.PaneID
	if err := store.SaveSession(session); err != nil {
		t.Fatal(err)
	}
	svc := NewService(Paths{StateDir: store.StateDir}, store, &stubRunner{})
	now := time.Now().UTC()
	event := AgentEvent{OakSessionID: session.ID, AgentRole: identity.Role, TmuxPaneID: identity.PaneID, SessionID: identity.PiSessionID, SessionFile: identity.SessionFile, ActivityTypingID: strings.Repeat("f", 32), Event: "campfire_typing"}
	handle := func(event AgentEvent) {
		t.Helper()
		if err := svc.HandleAgentEvent(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	handle(event)
	old := event
	old.Event = "campfire_typing_end"
	old.ActivityTypingID = strings.Repeat("e", 32)
	handle(old)
	stored, err := store.LoadSession(session.ID)
	if err != nil || stored.CampfireTyping[identity.Role].ID != event.ActivityTypingID || stored.AgentStatus != session.AgentStatus {
		t.Fatalf("stale event changed current writing or status: %+v, %v", stored, err)
	}
	model := DashboardModel{sessions: []Session{stored}, snapshotAt: now}
	for i := range 3 {
		model.motionFrame = i * animationFrameRate / 4
		if got := model.renderCampfireTyping(40, 2); len(got) != 1 || !strings.HasSuffix(ansi.Strip(got[0]), "architect writing"+strings.Repeat(".", i+1)) {
			t.Fatalf("typing frame %d: %q", i, got)
		}
	}
	if got, err := store.LoadCampfire(); err != nil || len(got) != 0 {
		t.Fatalf("typing signal became a public post: %+v, %v", got, err)
	}
	model.snapshotAt = now.Add(campfireTypingTTL + time.Second)
	if got := model.renderCampfireTyping(40, 2); len(got) != 0 {
		t.Fatal("disconnected writer did not expire")
	}
	event.Event, event.ActivityKind, event.ActivityMessage = "campfire", "discovery", "Actual post."
	event.ActivityRunID = strings.Repeat("b", 48)
	handle(event)
	stored, err = store.LoadSession(session.ID)
	if err != nil || len(stored.CampfireTyping) != 0 {
		t.Fatalf("post did not clear writing: %+v, %v", stored.CampfireTyping, err)
	}
	if posts, err := store.LoadCampfire(); err != nil || len(posts) != 1 || posts[0].RunID != event.ActivityRunID || posts[0].Message != event.ActivityMessage {
		t.Fatalf("post missing its original run: %+v, %v", posts, err)
	}
}
