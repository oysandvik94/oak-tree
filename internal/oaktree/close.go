package oaktree

import (
	"context"
	"fmt"
	"sort"
)

func (s *Service) closeTmuxSession(ctx context.Context, session Session, preferred string) (closeErr error) {
	live, err := ListTmuxSessions(ctx, s.Exec)
	if err != nil {
		return fmt.Errorf("list tmux sessions before closing %s: %w", session.ID, err)
	}
	target, err := closeTmuxTarget(session, live)
	if err != nil || target.ID == "" {
		return err
	}
	// A disappearing target is already closed, but a replacement with the same
	// name must not have its worktree or state removed.
	defer func() {
		if closeErr == nil {
			return
		}
		if latest, err := ListTmuxSessions(ctx, s.Exec); err == nil {
			if current, err := closeTmuxTarget(session, latest); err == nil && current.ID == "" {
				closeErr = nil
			}
		}
	}()

	clients, err := ListTmuxClients(ctx, s.Exec, target.ID)
	if err != nil {
		return fmt.Errorf("list clients attached to %s; session kept: %w", target.Name, err)
	}
	if len(clients) > 0 {
		managed, err := s.Store.ListSessions()
		if err != nil {
			return fmt.Errorf("find a surviving oak-tree session; session kept: %w", err)
		}
		fallback := closeFallbackTmuxSession(managed, live, target, preferred)
		if fallback.ID == "" {
			return fmt.Errorf("refusing to close %s with attached clients: no other live oak-tree session; open another session or detach its clients first", target.Name)
		}
		for _, client := range clients {
			if err := SwitchTmuxClient(ctx, s.Exec, client, target.ID, fallback.ID); err != nil {
				remaining, listErr := ListTmuxClients(ctx, s.Exec, target.ID)
				if listErr != nil {
					return fmt.Errorf("verify clients after switching %s to %s; session kept: %w", client.Name, fallback.Name, listErr)
				}
				for _, current := range remaining {
					if current == client {
						return fmt.Errorf("switch client %s from %s to %s; session kept: %w", client.Name, target.Name, fallback.Name, err)
					}
				}
			}
		}
		remaining, err := ListTmuxClients(ctx, s.Exec, target.ID)
		if err != nil {
			return fmt.Errorf("verify clients left %s; session kept: %w", target.Name, err)
		}
		if len(remaining) > 0 {
			return fmt.Errorf("refusing to close %s: clients are still attached; retry after switching them to another session", target.Name)
		}
	}
	if err := KillUnattachedTmuxSession(ctx, s.Exec, target.ID); err != nil {
		return fmt.Errorf("close tmux session %s; session kept: %w", target.Name, err)
	}
	return nil
}

func closeTmuxTarget(session Session, live []TmuxSession) (TmuxSession, error) {
	for _, current := range live {
		if current.Name != session.TmuxSessionName && (session.TmuxSessionID == "" || current.ID != session.TmuxSessionID) {
			continue
		}
		if current.Name != session.TmuxSessionName || (session.TmuxSessionID != "" && session.TmuxSessionID != current.ID) {
			return TmuxSession{}, fmt.Errorf("tmux session %s has changed identity; refusing to close it or remove its worktree", current.Name)
		}
		return current, nil
	}
	return TmuxSession{}, nil
}

func closeFallbackTmuxSession(managed []Session, live []TmuxSession, target TmuxSession, preferred string) TmuxSession {
	var candidates []TmuxSession
	for _, session := range managed {
		current, err := closeTmuxTarget(session, live)
		if err == nil && current.ID != "" && current.ID != target.ID && current.Name != target.Name {
			candidates = append(candidates, current)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Name < candidates[j].Name })
	for _, candidate := range candidates {
		if candidate.Name == preferred {
			return candidate
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return TmuxSession{}
}
