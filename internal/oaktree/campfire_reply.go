package oaktree

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const campfireReplyLimit = 2000

var (
	campfireRunIDPattern        = regexp.MustCompile(`^[0-9a-f]{48}$`)
	errCampfireRunClosed        = errors.New("The posting run has ended or is no longer available.")
	errCampfireReplyUnconfirmed = errors.New("Could not confirm the steer was queued. It was not retried.")
)

type campfireTarget struct {
	path     string
	identity officeBridgeIdentity
	runID    string
}

func findCampfireTarget(store *Store, post CampfireMessage) (campfireTarget, error) {
	if !campfireRunIDPattern.MatchString(post.RunID) || post.SourceSessionID == "" {
		return campfireTarget{}, errors.New("This post is not linked to a steerable run.")
	}
	session, err := loadCampfireSession(store, post.SourceSessionID)
	if err != nil {
		return campfireTarget{}, err
	}
	var target campfireTarget
	for _, bridge := range officeBridges(store.StateDir) {
		if bridge.CampfireRunID != post.RunID || bridge.Identity.ManagedSessionID != session.ID || !officeBridgeMatches(session, post.AgentRole, bridge.Identity) {
			continue
		}
		if target.path != "" {
			return campfireTarget{}, errors.New("The posting agent could not be identified uniquely.")
		}
		target = campfireTarget{path: bridge.path, identity: bridge.Identity, runID: post.RunID}
	}
	if target.path == "" {
		return campfireTarget{}, errCampfireRunClosed
	}
	return target, nil
}

func loadCampfireSession(store *Store, id string) (Session, error) {
	if id == "" || filepath.Base(id) != id {
		return Session{}, errCampfireRunClosed
	}
	session, err := store.LoadSession(id)
	if err != nil || session.ID != id {
		return Session{}, errCampfireRunClosed
	}
	return session, nil
}

func sendCampfireSteer(store *Store, target campfireTarget, post CampfireMessage, draft string) error {
	draft = strings.TrimSpace(draft)
	if draft == "" || utf8.RuneCountInString(draft) > campfireReplyLimit {
		return errors.New("Enter a reply of up to 2000 characters.")
	}
	if target.path == "" || post.RunID != target.runID || post.SourceSessionID != target.identity.ManagedSessionID {
		return errCampfireRunClosed
	}
	session, err := loadCampfireSession(store, post.SourceSessionID)
	if err != nil || !officeBridgeMatches(session, post.AgentRole, target.identity) {
		return errCampfireRunClosed
	}
	var requestID [16]byte
	if _, err := rand.Read(requestID[:]); err != nil {
		return errors.New("Could not prepare the steer.")
	}
	payload := map[string]any{
		"op": "campfire_steer", "identity": target.identity, "runId": target.runID, "requestId": hex.EncodeToString(requestID[:]),
		"text": "Original Campfire update (quoted for context):\n> " + post.Message + "\n\nReply:\n" + draft,
	}
	// Only the preflighted socket gets a send attempt, even when its reply is lost.
	reply, err := officeBridgeRequest(target.path, payload, time.Second)
	if err != nil {
		return errCampfireReplyUnconfirmed
	}
	if reply.OK {
		return nil
	}
	switch reply.Error {
	case "closed":
		return errCampfireRunClosed
	case "busy":
		return errors.New("Pi is between steps. Try again if the run is still active.")
	case "full":
		return errors.New("This run has reached its Campfire steer limit.")
	case "invalid":
		return errors.New("Pi rejected the steer.")
	default:
		return errCampfireReplyUnconfirmed
	}
}
