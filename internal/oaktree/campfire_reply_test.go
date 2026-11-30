package oaktree

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type campfireWireRequest struct {
	Op        string
	RunID     string
	RequestID string
	Identity  officeBridgeIdentity
	Text      string
}

func campfireTestBridge(t *testing.T, store *Store, name string, listed officeBridgeReply, result *officeBridgeReply) <-chan campfireWireRequest {
	t.Helper()
	dir := filepath.Join(store.StateDir, "office-bridges")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", filepath.Join(dir, strings.Repeat(name, 24)+".sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	sends := make(chan campfireWireRequest, 8)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			var req campfireWireRequest
			if json.NewDecoder(conn).Decode(&req) == nil {
				if req.Op == "list" {
					_ = json.NewEncoder(conn).Encode(listed)
				} else {
					sends <- req
					if result != nil {
						_ = json.NewEncoder(conn).Encode(result)
					}
				}
			}
			_ = conn.Close()
		}
	}()
	return sends
}

func TestCampfireReplyBindsOriginalAgentAndRun(t *testing.T) {
	store, session, identity := officeQuestionFixture(t)
	run := strings.Repeat("a", 48)
	post := CampfireMessage{SourceSessionID: session.ID, AgentRole: identity.Role, RunID: run, Message: "Found the original cause 👀."}
	otherRun := strings.Repeat("b", 48)
	other := campfireTestBridge(t, store, "b", officeBridgeReply{OK: true, Identity: identity, CampfireRunID: otherRun}, &officeBridgeReply{OK: true})
	wrongAgent := identity
	wrongAgent.Role = "junior"
	junior := campfireTestBridge(t, store, "c", officeBridgeReply{OK: true, Identity: wrongAgent, CampfireRunID: run}, &officeBridgeReply{OK: true})
	if _, err := findCampfireTarget(store, post); !errors.Is(err, errCampfireRunClosed) {
		t.Fatalf("resolved a different run or role: %v", err)
	}
	original := campfireTestBridge(t, store, "a", officeBridgeReply{OK: true, Identity: identity, CampfireRunID: run}, &officeBridgeReply{OK: true})
	target, err := findCampfireTarget(store, post)
	if err != nil {
		t.Fatal(err)
	}
	if err := sendCampfireSteer(store, target, post, "Look at the retry path next."); err != nil {
		t.Fatal(err)
	}
	select {
	case req := <-original:
		if req.Op != "campfire_steer" || req.RunID != run || req.Identity != identity || len(req.RequestID) != 32 || !strings.Contains(req.Text, "> "+post.Message+"\n\nReply:\nLook at the retry path next.") {
			t.Fatalf("incorrect private request: %+v", req)
		}
	default:
		t.Fatal("no request sent to original bridge")
	}
	agent := session.Agents[identity.Role]
	agent.SessionID = "replacement"
	session.Agents[identity.Role] = agent
	if err := store.SaveSession(session); err != nil {
		t.Fatal(err)
	}
	if err := sendCampfireSteer(store, target, post, "This must not be sent."); !errors.Is(err, errCampfireRunClosed) {
		t.Fatalf("send after replacement: %v", err)
	}
	if len(original)+len(other)+len(junior) != 0 {
		t.Fatal("steer was resent or rerouted")
	}
	if posts, err := store.LoadCampfire(); err != nil || len(posts) != 0 {
		t.Fatalf("reply leaked to the Campfire archive: %+v, %v", posts, err)
	}
}

func TestCampfireReplyDoesNotRetryLostAcknowledgment(t *testing.T) {
	store, session, identity := officeQuestionFixture(t)
	post := CampfireMessage{SourceSessionID: session.ID, AgentRole: identity.Role, RunID: strings.Repeat("a", 48), Message: "Found a useful lead."}
	original := campfireTestBridge(t, store, "a", officeBridgeReply{OK: true, Identity: identity, CampfireRunID: post.RunID}, nil)
	other := campfireTestBridge(t, store, "b", officeBridgeReply{OK: true, Identity: identity, CampfireRunID: strings.Repeat("b", 48)}, &officeBridgeReply{OK: true})
	target, err := findCampfireTarget(store, post)
	if err != nil {
		t.Fatal(err)
	}
	if err := sendCampfireSteer(store, target, post, "Unconfirmed draft"); !errors.Is(err, errCampfireReplyUnconfirmed) {
		t.Fatalf("lost ack = %v, want unconfirmed", err)
	}
	if len(original) != 1 || len(other) != 0 {
		t.Fatal("uncertain send was retried or rerouted")
	}
}
