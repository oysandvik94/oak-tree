package oaktree

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestListTmuxSessionsDistinguishesMissingServerFromFailures(t *testing.T) {
	for _, tc := range []struct {
		message string
		missing bool
	}{
		{"no server running on /tmp/isolated-test/default\n", true},
		{"no sessions\n", true},
		{"error connecting to /tmp/isolated-test/default (No such file or directory)\n", true},
		{"error connecting to /tmp/isolated-test/default (Permission denied)\n", false},
		{"connection reset by peer", false},
		{"context canceled", false},
	} {
		t.Run(tc.message, func(t *testing.T) {
			runner := &stubRunner{outputFunc: func(string, []string) ([]byte, error) {
				return nil, newCommandError("", "tmux", nil, nil, []byte(tc.message), errors.New("exit status 1"))
			}}
			live, err := ListTmuxSessions(context.Background(), runner)
			if (err == nil) != tc.missing || len(live) != 0 {
				t.Fatalf("sessions=%v, error=%v, missing=%v", live, err, tc.missing)
			}
		})
	}
}

func TestCloseTmuxListingsRejectMalformedOutput(t *testing.T) {
	for _, output := range []string{"oak-only-name\n", "$1\t\n", "not-an-id\toak\n", "$1;kill-server\toak\n"} {
		runner := &stubRunner{outputFunc: func(string, []string) ([]byte, error) { return []byte(output), nil }}
		if _, err := ListTmuxSessions(context.Background(), runner); err == nil {
			t.Fatalf("accepted malformed session listing %q", output)
		}
	}
	for _, output := range []string{"/dev/pts/1\n", "\t100\t200\n", "/dev/pts/1\tx\t200\n", "/dev/pts/1\t100\t0\n"} {
		runner := &stubRunner{outputFunc: func(string, []string) ([]byte, error) { return []byte(output), nil }}
		if _, err := ListTmuxClients(context.Background(), runner, "$1"); err == nil {
			t.Fatalf("accepted malformed client listing %q", output)
		}
	}
}

func TestSwitchTmuxClientEscapesNestedCommandAndFormat(t *testing.T) {
	client := TmuxClient{Name: "/dev/pts/'#{,}; kill-server", PID: "123", Created: "456"}
	var got []string
	runner := &stubRunner{runFunc: func(name string, args []string) error {
		if name != "tmux" {
			t.Fatalf("command = %s", name)
		}
		got = args
		return nil
	}}
	if err := SwitchTmuxClient(context.Background(), runner, client, "$1", "$2"); err != nil {
		t.Fatal(err)
	}
	want := []string{"if-shell", "-F", "-t", "$1", "#{L:#{?#{&&:#{&&:#{==:#{client_pid},123},#{==:#{client_created},456}},#{&&:#{==:#{client_name},/dev/pts/'##{#,#}; kill-server},#{==:#{client_session},#{session_name}}}},1,}}", "switch-client -c '/dev/pts/'\\''#{,}; kill-server' -t '$2'"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("switch args = %q, want %q", got, want)
	}
}

func TestKillUnattachedTmuxSessionRequiresPositiveAcknowledgment(t *testing.T) {
	for _, output := range []string{"oak-close-done\n", "oak-close-attached\n", "", "unexpected output"} {
		runner := &stubRunner{outputFunc: func(string, []string) ([]byte, error) { return []byte(output), nil }}
		err := KillUnattachedTmuxSession(context.Background(), runner, "$1")
		if (err == nil) != strings.HasPrefix(output, "oak-close-done") {
			t.Fatalf("output=%q, error=%v", output, err)
		}
	}
}
