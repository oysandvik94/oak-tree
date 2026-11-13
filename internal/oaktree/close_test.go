package oaktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// closeRunner models the synchronous tmux guards without connecting to a server.
type closeRunner struct {
	t          *testing.T
	sessions   map[string]string
	clients    map[TmuxClient]string
	identities []TmuxClient
	calls      []string
	before     func(string) error
	noSwitch   bool
	dirty      bool
}

func (r *closeRunner) event(operation string) error {
	r.calls = append(r.calls, operation)
	if r.before != nil {
		return r.before(operation)
	}
	return nil
}

func (r *closeRunner) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	r.t.Helper()
	if name == "git" && argsContain(args, "status") {
		if err := r.event("git status"); err != nil {
			return nil, err
		}
		if r.dirty {
			return []byte("?? unsaved.go\n"), nil
		}
		return nil, nil
	}
	if name != "tmux" || len(args) == 0 {
		r.t.Fatalf("unexpected output command: %s %q", name, args)
	}
	if err := r.event(args[0]); err != nil {
		return nil, err
	}
	var rows []string
	switch args[0] {
	case "list-sessions":
		if !reflect.DeepEqual(args, []string{"list-sessions", "-F", "#{session_id}\t#{session_name}"}) {
			r.t.Fatalf("list-sessions args = %q", args)
		}
		for id, name := range r.sessions {
			rows = append(rows, id+"\t"+name)
		}
	case "list-clients":
		if len(args) != 5 || args[1] != "-t" || args[2] != "$1" || args[3] != "-F" || args[4] != "#{client_name}\t#{client_pid}\t#{client_created}" {
			r.t.Fatalf("list-clients args = %q; must target only closing session", args)
		}
		if _, ok := r.sessions[args[2]]; !ok {
			return nil, errors.New("can't find session")
		}
		for client, session := range r.clients {
			if session == args[2] {
				rows = append(rows, client.Name+"\t"+client.PID+"\t"+client.Created)
			}
		}
	case "if-shell":
		want := []string{"if-shell", "-F", "-t", "$1", "#{==:#{session_attached},0}", "kill-session -t '$1' ; display-message -p oak-close-done", "display-message -p oak-close-attached"}
		if !reflect.DeepEqual(args, want) {
			r.t.Fatalf("unguarded or unexpected kill: %q", args)
		}
		if _, ok := r.sessions["$1"]; !ok {
			return nil, errors.New("can't find session")
		}
		for _, session := range r.clients {
			if session == "$1" {
				return []byte("oak-close-attached\n"), nil
			}
		}
		if err := r.event("kill"); err != nil {
			return nil, err
		}
		delete(r.sessions, "$1")
		return []byte("oak-close-done\n"), nil
	default:
		r.t.Fatalf("unexpected tmux output: %q", args)
	}
	sort.Strings(rows)
	return []byte(strings.Join(rows, "\n")), nil
}

func (r *closeRunner) CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	return r.Output(ctx, name, args...)
}

func (r *closeRunner) Run(_ context.Context, name string, args ...string) error {
	r.t.Helper()
	if name == "git" {
		return r.event("git " + strings.Join(args[2:], " "))
	}
	if name != "tmux" || len(args) != 6 || !reflect.DeepEqual(args[:4], []string{"if-shell", "-F", "-t", "$1"}) {
		r.t.Fatalf("unguarded or unexpected switch: %s %q", name, args)
	}
	for _, client := range r.identities {
		for _, fallback := range []string{"$2", "$3", "$4"} {
			command := "switch-client -c " + shellQuote(client.Name) + " -t " + shellQuote(fallback)
			if args[5] != command {
				continue
			}
			condition := fmt.Sprintf("#{L:#{?#{&&:#{&&:#{==:#{client_pid},%s},#{==:#{client_created},%s}},#{&&:#{==:#{client_name},%s},#{==:#{client_session},#{session_name}}}},1,}}", client.PID, client.Created, client.Name)
			if args[4] != condition {
				r.t.Fatalf("switch condition = %q, want %q", args[4], condition)
			}
			if err := r.event("switch " + client.Name + " " + fallback); err != nil {
				return err
			}
			if _, ok := r.sessions["$1"]; !ok {
				return errors.New("can't find session")
			}
			// A moved/disappeared/replaced client must not be switched.
			if r.clients[client] != "$1" {
				return nil
			}
			if _, ok := r.sessions[fallback]; !ok {
				return errors.New("fallback disappeared")
			}
			if !r.noSwitch {
				r.clients[client] = fallback
			}
			return nil
		}
	}
	r.t.Fatalf("unexpected switch command: %q", args)
	return nil
}

func newCloseFixture(t *testing.T) (*Service, *closeRunner, Session) {
	t.Helper()
	store := NewStore(t.TempDir())
	target := Session{ID: "closing", TmuxSessionID: "$1", TmuxSessionName: "oak-closing"}
	for _, session := range []Session{target, {ID: "next", TmuxSessionID: "$2", TmuxSessionName: "oak-next"}, {ID: "alpha", TmuxSessionID: "$3", TmuxSessionName: "oak-alpha"}, {ID: "stale", TmuxSessionID: "$9", TmuxSessionName: "oak-stale"}} {
		if err := store.SaveSession(session); err != nil {
			t.Fatal(err)
		}
	}
	clients := []TmuxClient{{Name: "/dev/pts/11", PID: "101", Created: "1000"}, {Name: "/dev/pts/12", PID: "102", Created: "1000"}, {Name: "/dev/pts/13", PID: "103", Created: "1000"}}
	runner := &closeRunner{t: t, sessions: map[string]string{"$1": "oak-closing", "$2": "oak-next", "$3": "oak-alpha", "$4": "unmanaged"}, clients: map[TmuxClient]string{clients[0]: "$1", clients[1]: "$1", clients[2]: "$4"}, identities: clients}
	return NewService(Paths{StateDir: store.StateDir}, store, runner), runner, target
}

func TestCloseSessionSwitchesOnlyTargetClientsBeforeCleanup(t *testing.T) {
	for _, env := range []string{"", "/tmp/isolated-test,1,0"} {
		t.Run("TMUX="+env, func(t *testing.T) {
			t.Setenv("TMUX", env)
			svc, runner, target := newCloseFixture(t)
			target.OwnedWorktree, target.Workdir, target.Root = true, t.TempDir(), t.TempDir()
			if err := svc.Store.SaveSession(target); err != nil {
				t.Fatal(err)
			}
			if err := svc.CloseSession(context.Background(), target.ID); err != nil {
				t.Fatal(err)
			}
			for i, client := range runner.identities {
				want := "$3"
				if i == 2 {
					want = "$4"
				}
				if runner.clients[client] != want {
					t.Fatalf("client %s in %s, want %s", client.Name, runner.clients[client], want)
				}
			}
			want := []string{"git status", "list-sessions", "list-clients", "switch /dev/pts/11 $3", "switch /dev/pts/12 $3", "list-clients", "if-shell", "kill", "git clean -fdX", "git worktree remove " + target.Workdir, "git worktree prune"}
			if !reflect.DeepEqual(runner.calls, want) {
				t.Fatalf("calls = %q, want %q", runner.calls, want)
			}
			if _, err := svc.Store.LoadSession(target.ID); !os.IsNotExist(err) {
				t.Fatalf("closed session state was not removed: %v", err)
			}
		})
	}
}

func TestCloseSessionFallbackPreference(t *testing.T) {
	for _, preferred := range []string{"oak-next", "oak-stale", "oak-closing", "unmanaged", "missing"} {
		t.Run(preferred, func(t *testing.T) {
			svc, runner, target := newCloseFixture(t)
			if err := svc.CloseSessionWithFallback(context.Background(), target.ID, preferred); err != nil {
				t.Fatal(err)
			}
			want := "$3"
			if preferred == "oak-next" {
				want = "$2"
			}
			if runner.clients[runner.identities[0]] != want {
				t.Fatalf("fallback = %s, want %s", runner.clients[runner.identities[0]], want)
			}
		})
	}
}

func TestCloseSessionSafelyRefuses(t *testing.T) {
	for _, scenario := range []struct {
		name  string
		setup func(*closeRunner)
		want  string
	}{
		{"no surviving managed fallback", func(r *closeRunner) { delete(r.sessions, "$2"); delete(r.sessions, "$3") }, "no other live oak-tree session"},
		{"target replaced", func(r *closeRunner) { delete(r.sessions, "$1"); r.sessions["$8"] = "oak-closing" }, "changed identity"},
		{"target renamed", func(r *closeRunner) { r.sessions["$1"] = "unrelated" }, "changed identity"},
		{"list sessions fails", func(r *closeRunner) { r.before = failCloseOperation("list-sessions") }, "list tmux sessions"},
		{"list clients fails", func(r *closeRunner) { r.before = failCloseOperation("list-clients") }, "list clients attached"},
		{"switch fails", func(r *closeRunner) { r.before = failCloseOperation("switch /dev/pts/11 $3") }, "switch client"},
		{"successful switch did not move client", func(r *closeRunner) { r.noSwitch = true }, "clients are still attached"},
		{"verification fails", func(r *closeRunner) {
			n := 0
			r.before = func(op string) error {
				if op == "list-clients" {
					n++
					if n == 2 {
						return errors.New("verification failed")
					}
				}
				return nil
			}
		}, "verify clients left"},
		{"kill fails", func(r *closeRunner) { r.before = failCloseOperation("kill") }, "close tmux session"},
		{"fallback disappears", func(r *closeRunner) {
			r.before = func(op string) error {
				if strings.HasPrefix(op, "switch ") {
					delete(r.sessions, "$3")
				}
				return nil
			}
		}, "fallback disappeared"},
		{"client attaches just before kill", func(r *closeRunner) {
			r.before = func(op string) error {
				if op == "if-shell" {
					r.clients[TmuxClient{Name: "new", PID: "999", Created: "2000"}] = "$1"
				}
				return nil
			}
		}, "clients may still be attached"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			svc, runner, target := newCloseFixture(t)
			target.OwnedWorktree, target.Workdir = true, t.TempDir()
			if err := svc.Store.SaveSession(target); err != nil {
				t.Fatal(err)
			}
			scenario.setup(runner)
			err := svc.CloseSession(context.Background(), target.ID)
			if err == nil || !strings.Contains(err.Error(), scenario.want) {
				t.Fatalf("close error = %v, want %q", err, scenario.want)
			}
			if _, err := svc.Store.LoadSession(target.ID); err != nil {
				t.Fatalf("session state removed after failed close: %v", err)
			}
			if runner.clients[runner.identities[2]] != "$4" {
				t.Fatal("unrelated client was moved")
			}
			if argsContain(runner.calls, "kill") && scenario.name != "kill fails" {
				t.Fatal("target was killed after unsafe close")
			}
			if argsContain(runner.calls, "git clean -fdX") {
				t.Fatal("worktree cleanup ran after unsafe close")
			}
		})
	}
}

func failCloseOperation(operation string) func(string) error {
	return func(current string) error {
		if current == operation {
			return errors.New("injected failure")
		}
		return nil
	}
}

func TestCloseSessionHandlesClientRaces(t *testing.T) {
	for _, race := range []string{"disappeared", "disappeared with switch error", "moved elsewhere", "identity replaced"} {
		t.Run(race, func(t *testing.T) {
			svc, runner, target := newCloseFixture(t)
			client := runner.identities[0]
			runner.before = func(operation string) error {
				if operation == "switch "+client.Name+" $3" {
					delete(runner.clients, client)
					switch race {
					case "moved elsewhere":
						runner.clients[client] = "$4"
					case "identity replaced":
						replacement := client
						replacement.PID = "999"
						runner.clients[replacement] = "$4"
					case "disappeared with switch error":
						return errors.New("client disappeared")
					}
				}
				return nil
			}
			if err := svc.CloseSession(context.Background(), target.ID); err != nil {
				t.Fatal(err)
			}
			if race == "moved elsewhere" && runner.clients[client] != "$4" {
				t.Fatal("client was pulled back from its unrelated session")
			}
		})
	}
}

func TestCloseSessionHandlesMissingTargetAndWorktree(t *testing.T) {
	for _, at := range []string{"initial", "list-clients", "switch /dev/pts/11 $3", "if-shell", "worktree missing"} {
		t.Run(at, func(t *testing.T) {
			svc, runner, target := newCloseFixture(t)
			if at == "initial" || at == "worktree missing" {
				delete(runner.sessions, "$1")
			}
			if at == "worktree missing" {
				target.OwnedWorktree = true
				target.Workdir = filepath.Join(t.TempDir(), "missing")
				if err := svc.Store.SaveSession(target); err != nil {
					t.Fatal(err)
				}
			}
			runner.before = func(operation string) error {
				if operation == at {
					delete(runner.sessions, "$1")
				}
				return nil
			}
			if err := svc.CloseSession(context.Background(), target.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Store.LoadSession(target.ID); !os.IsNotExist(err) {
				t.Fatalf("stale state not removed: %v", err)
			}
			if argsContain(runner.calls, "kill") {
				t.Fatal("killed a missing session")
			}
		})
	}
}

func TestCloseSessionWithoutTargetClientsNeedsNoFallback(t *testing.T) {
	svc, runner, target := newCloseFixture(t)
	runner.clients = map[TmuxClient]string{runner.identities[2]: "$4"}
	delete(runner.sessions, "$2")
	delete(runner.sessions, "$3")
	if err := svc.CloseSession(context.Background(), target.ID); err != nil {
		t.Fatal(err)
	}
	if runner.clients[runner.identities[2]] != "$4" {
		t.Fatal("unrelated client moved")
	}
}

func TestCloseSessionDirtyGuardPrecedesAllTmuxMutations(t *testing.T) {
	for _, statusError := range []bool{false, true} {
		t.Run(fmt.Sprint(statusError), func(t *testing.T) {
			svc, runner, target := newCloseFixture(t)
			target.OwnedWorktree, target.Workdir = true, t.TempDir()
			if err := svc.Store.SaveSession(target); err != nil {
				t.Fatal(err)
			}
			runner.dirty = true
			if statusError {
				runner.before = failCloseOperation("git status")
			}
			if err := svc.CloseSession(context.Background(), target.ID); err == nil {
				t.Fatal("dirty/unknown worktree was closed")
			}
			if !reflect.DeepEqual(runner.calls, []string{"git status"}) {
				t.Fatalf("calls = %q", runner.calls)
			}
			if _, err := svc.Store.LoadSession(target.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCloseSessionKeepsReplacementTargetDuringClose(t *testing.T) {
	svc, runner, target := newCloseFixture(t)
	runner.before = func(operation string) error {
		if operation == "list-clients" {
			delete(runner.sessions, "$1")
			runner.sessions["$8"] = "oak-closing"
		}
		return nil
	}
	if err := svc.CloseSession(context.Background(), target.ID); err == nil {
		t.Fatal("replacement target allowed cleanup")
	}
	if _, err := svc.Store.LoadSession(target.ID); err != nil {
		t.Fatal(err)
	}
	if argsContain(runner.calls, "kill") {
		t.Fatal("replacement target was killed")
	}
}

func TestCloseSessionDoesNotUseReplacedFallback(t *testing.T) {
	svc, runner, target := newCloseFixture(t)
	delete(runner.sessions, "$2")
	runner.sessions["$8"] = "oak-next"
	if err := svc.CloseSessionWithFallback(context.Background(), target.ID, "oak-next"); err != nil {
		t.Fatal(err)
	}
	if runner.clients[runner.identities[0]] != "$3" {
		t.Fatal("replaced preferred fallback was used")
	}
}

func TestCloseSessionPartialSwitchFailureKeepsTargetAndState(t *testing.T) {
	svc, runner, target := newCloseFixture(t)
	runner.before = failCloseOperation("switch /dev/pts/12 $3")
	if err := svc.CloseSession(context.Background(), target.ID); err == nil {
		t.Fatal("partial switch failure was ignored")
	}
	if runner.clients[runner.identities[0]] != "$3" || runner.clients[runner.identities[1]] != "$1" {
		t.Fatal("partial switch positions changed unexpectedly")
	}
	if _, err := svc.Store.LoadSession(target.ID); err != nil {
		t.Fatal(err)
	}
	if argsContain(runner.calls, "kill") {
		t.Fatal("target was killed after partial switch")
	}
}

func TestCloseSessionHandlesWorktreeDisappearingDuringClose(t *testing.T) {
	svc, runner, target := newCloseFixture(t)
	target.OwnedWorktree, target.Workdir = true, t.TempDir()
	if err := svc.Store.SaveSession(target); err != nil {
		t.Fatal(err)
	}
	runner.before = func(operation string) error {
		if operation == "kill" {
			return os.Remove(target.Workdir)
		}
		return nil
	}
	if err := svc.CloseSession(context.Background(), target.ID); err != nil {
		t.Fatal(err)
	}
	if argsContain(runner.calls, "git clean -fdX") {
		t.Fatal("attempted cleanup of missing worktree")
	}
}

func TestCloseSessionConfirmsMissingServerBeforeRemovingState(t *testing.T) {
	for _, missing := range []bool{true, false} {
		svc, runner, target := newCloseFixture(t)
		runner.before = func(operation string) error {
			if operation == "list-sessions" {
				if missing {
					return errors.New("no server running on /tmp/isolated-test/default")
				}
				return errors.New("permission denied")
			}
			return nil
		}
		err := svc.CloseSession(context.Background(), target.ID)
		if (err == nil) != missing {
			t.Fatalf("missing=%v, error=%v", missing, err)
		}
		_, err = svc.Store.LoadSession(target.ID)
		if os.IsNotExist(err) != missing {
			t.Fatalf("missing=%v, state error=%v", missing, err)
		}
		for _, call := range runner.calls {
			if strings.HasPrefix(call, "switch ") || call == "kill" {
				t.Fatal("mutated tmux with unavailable server")
			}
		}
	}
}
