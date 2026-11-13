package oaktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TmuxSession struct {
	Name        string
	ID          string
	LeftPaneID  string
	RightPaneID string
}

type TmuxPane struct {
	ID      string
	Command string
	Path    string
}

func NewSessionCommandArgs(sessionName, workdir string, command []string) []string {
	args := []string{"new-session", "-d", "-P", "-F", "#{session_id}\t#{pane_id}", "-s", sessionName, "-c", workdir}
	args = append(args, command...)
	return args
}

func SplitWindowCommandArgs(target, workdir string, command []string) []string {
	args := []string{"split-window", "-h", "-b", "-p", "60", "-t", target, "-c", workdir, "-P", "-F", "#{pane_id}"}
	args = append(args, command...)
	return args
}

func PaneIdCommandArgs(target string) []string {
	return []string{"display-message", "-p", "-t", target, "#{pane_id}"}
}

func PaneSessionIdCommandArgs(target string) []string {
	return []string{"display-message", "-p", "-t", target, "#{session_id}"}
}

func CapturePaneArgs(target string, lines int) []string {
	return []string{"capture-pane", "-p", "-J", "-t", target, "-S", fmt.Sprintf("-%d", lines)}
}

func ListPanesArgs(target string) []string {
	return []string{"list-panes", "-s", "-t", target, "-F", "#{pane_id}\t#{pane_current_command}\t#{pane_current_path}"}
}

// Session user options published for tools that need to locate the panes of
// an oak-tree session, such as editor/agent bridges.
const (
	TmuxOptionSessionID = "@oak_tree_session_id"
	TmuxOptionNvimPane  = "@oak_nvim_pane"
	TmuxOptionPiPane    = "@oak_pi_pane"
)

func SetSessionOptionArgs(target, option, value string) []string {
	return []string{"set-option", "-t", target, option, value}
}

// OakSessionOptionsArgs builds one tmux invocation that sets every non-empty
// oak-tree session option, chaining commands with tmux's ";" separator.
func OakSessionOptionsArgs(target, oakSessionID, nvimPaneID, piPaneID string) []string {
	var args []string
	for _, option := range []struct{ name, value string }{
		{TmuxOptionSessionID, oakSessionID},
		{TmuxOptionNvimPane, nvimPaneID},
		{TmuxOptionPiPane, piPaneID},
	} {
		if strings.TrimSpace(option.value) == "" {
			continue
		}
		if len(args) > 0 {
			args = append(args, ";")
		}
		args = append(args, SetSessionOptionArgs(target, option.name, option.value)...)
	}
	return args
}

// SetOakSessionOptions publishes the oak-tree session and pane IDs as tmux
// session user options. It is a no-op when there is no target or nothing to set.
func SetOakSessionOptions(ctx context.Context, runner Runner, target, oakSessionID, nvimPaneID, piPaneID string) error {
	if strings.TrimSpace(target) == "" {
		return nil
	}
	args := OakSessionOptionsArgs(target, oakSessionID, nvimPaneID, piPaneID)
	if len(args) == 0 {
		return nil
	}
	return runner.Run(ctx, "tmux", args...)
}

func KillSessionArgs(target string) []string {
	return []string{"kill-session", "-t", target}
}

func SwitchSessionArgs(target string) []string {
	return []string{"switch-client", "-t", target}
}

func AttachSessionArgs(target string) []string {
	return []string{"attach-session", "-t", target}
}

func DisplayPopupArgs(binary string) []string {
	return []string{"display-popup", "-E", "-w", "95%", "-h", "95%", "--", binary}
}

func CreateTmuxSession(ctx context.Context, runner Runner, sessionName, workdir string) (TmuxSession, error) {
	return CreateTmuxSessionWithCommand(ctx, runner, sessionName, workdir, []string{"pi"})
}

func CreateTmuxSessionWithCommand(ctx context.Context, runner Runner, sessionName, workdir string, right []string) (TmuxSession, error) {
	left := []string{"nvim"}
	if len(right) == 0 {
		right = []string{"pi"}
	}
	idBytes, err := runner.Output(ctx, "tmux", NewSessionCommandArgs(sessionName, workdir, left)...)
	if err != nil {
		return TmuxSession{}, err
	}
	defer func() {
		if err != nil {
			_ = KillTmuxSession(ctx, runner, sessionName)
		}
	}()
	sessionID, leftPaneID, err := parseTmuxSessionOutput(idBytes)
	if err != nil {
		return TmuxSession{}, err
	}
	rightID, err := runner.Output(ctx, "tmux", SplitWindowCommandArgs(leftPaneID, workdir, right)...)
	if err != nil {
		return TmuxSession{}, err
	}
	return TmuxSession{
		Name:        sessionName,
		ID:          sessionID,
		LeftPaneID:  leftPaneID,
		RightPaneID: strings.TrimSpace(string(rightID)),
	}, nil
}

func CreateAgentWindow(ctx context.Context, runner Runner, sessionName, workdir string, command []string) (string, error) {
	args := []string{"new-window", "-d", "-P", "-F", "#{pane_id}", "-t", sessionName, "-n", "oak-junior", "-c", workdir}
	args = append(args, command...)
	output, err := runner.Output(ctx, "tmux", args...)
	if err != nil {
		return "", err
	}
	pane := strings.TrimSpace(string(output))
	if pane == "" {
		return "", fmt.Errorf("tmux did not return the junior pane id")
	}
	return pane, nil
}

func SetAgentPaneOptions(ctx context.Context, runner Runner, target, architect, junior string) error {
	args := SetSessionOptionArgs(target, "@oak_architect_pane", architect)
	args = append(args, ";")
	args = append(args, SetSessionOptionArgs(target, "@oak_junior_pane", junior)...)
	return runner.Run(ctx, "tmux", args...)
}

func parseTmuxSessionOutput(output []byte) (string, string, error) {
	fields := strings.SplitN(strings.TrimSpace(string(output)), "\t", 2)
	if len(fields) != 2 {
		return "", "", fmt.Errorf("tmux new-session output did not include session and pane ids: %q", strings.TrimSpace(string(output)))
	}
	return strings.TrimSpace(fields[0]), strings.TrimSpace(fields[1]), nil
}

func CapturePane(ctx context.Context, runner Runner, target string, lines int) (string, error) {
	data, err := runner.Output(ctx, "tmux", CapturePaneArgs(target, lines)...)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ListPanes(ctx context.Context, runner Runner, target string) ([]TmuxPane, error) {
	data, err := runner.Output(ctx, "tmux", ListPanesArgs(target)...)
	if err != nil {
		return nil, err
	}
	return parseTmuxPanes(data), nil
}

func parseTmuxPanes(output []byte) []TmuxPane {
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	panes := make([]TmuxPane, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			continue
		}
		panes = append(panes, TmuxPane{
			ID:      strings.TrimSpace(fields[0]),
			Command: strings.TrimSpace(fields[1]),
			Path:    strings.TrimSpace(fields[2]),
		})
	}
	return panes
}

func KillTmuxSession(ctx context.Context, runner Runner, target string) error {
	return runner.Run(ctx, "tmux", KillSessionArgs(target)...)
}

func ListTmuxSessions(ctx context.Context, runner Runner) ([]TmuxSession, error) {
	output, err := runner.Output(ctx, "tmux", "list-sessions", "-F", "#{session_id}\t#{session_name}")
	if err != nil {
		message := err.Error()
		var commandErr *commandError
		if errors.As(err, &commandErr) {
			message = commandErr.stderr
		}
		message = strings.TrimSpace(message)
		if strings.HasPrefix(message, "no server running on ") || message == "no sessions" ||
			(strings.HasPrefix(message, "error connecting to ") && strings.Contains(message, "(No such file or directory)")) {
			return nil, nil
		}
		return nil, err
	}
	var sessions []TmuxSession
	for _, line := range strings.Split(strings.TrimSuffix(string(output), "\n"), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 2 || !validTmuxSessionID(fields[0]) || fields[1] == "" {
			return nil, fmt.Errorf("invalid tmux session listing: %q", line)
		}
		sessions = append(sessions, TmuxSession{ID: fields[0], Name: fields[1]})
	}
	return sessions, nil
}

type TmuxClient struct {
	Name    string
	PID     string
	Created string
}

func ListTmuxClients(ctx context.Context, runner Runner, target string) ([]TmuxClient, error) {
	output, err := runner.Output(ctx, "tmux", "list-clients", "-t", target, "-F", "#{client_name}\t#{client_pid}\t#{client_created}")
	if err != nil {
		return nil, err
	}
	var clients []TmuxClient
	for _, line := range strings.Split(strings.TrimSuffix(string(output), "\n"), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || fields[0] == "" || !positiveTmuxNumber(fields[1]) || !positiveTmuxNumber(fields[2]) {
			return nil, fmt.Errorf("invalid tmux client listing: %q", line)
		}
		clients = append(clients, TmuxClient{Name: fields[0], PID: fields[1], Created: fields[2]})
	}
	return clients, nil
}

func SwitchTmuxClient(ctx context.Context, runner Runner, client TmuxClient, source, target string) error {
	if !validTmuxSessionID(source) || !validTmuxSessionID(target) || source == target ||
		client.Name == "" || !positiveTmuxNumber(client.PID) || !positiveTmuxNumber(client.Created) {
		return fmt.Errorf("invalid tmux client switch identity")
	}
	// L: preserves the target session's format context, so compare each client's
	// actual session name, not session_id. The synchronous -F branch and switch
	// run in one server queue without yielding to another client's commands.
	name := strings.NewReplacer("#", "##", ",", "#,", "}", "#}").Replace(client.Name)
	condition := fmt.Sprintf("#{L:#{?#{&&:#{&&:#{==:#{client_pid},%s},#{==:#{client_created},%s}},#{&&:#{==:#{client_name},%s},#{==:#{client_session},#{session_name}}}},1,}}", client.PID, client.Created, name)
	command := "switch-client -c " + shellQuote(client.Name) + " -t " + shellQuote(target)
	return runner.Run(ctx, "tmux", "if-shell", "-F", "-t", source, condition, command)
}

func KillUnattachedTmuxSession(ctx context.Context, runner Runner, target string) error {
	if !validTmuxSessionID(target) {
		return fmt.Errorf("invalid tmux session identity")
	}
	// Keep the final attachment check in tmux's synchronous command queue. A
	// separate list-clients followed by kill-session could detach a new client.
	command := "kill-session -t " + shellQuote(target) + " ; display-message -p oak-close-done"
	output, err := runner.Output(ctx, "tmux", "if-shell", "-F", "-t", target,
		"#{==:#{session_attached},0}", command, "display-message -p oak-close-attached")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(output)) != "oak-close-done" {
		return fmt.Errorf("refusing to kill a session while clients may still be attached; switch them elsewhere and retry")
	}
	return nil
}

func validTmuxSessionID(id string) bool {
	if len(id) < 2 || id[0] != '$' {
		return false
	}
	_, err := strconv.ParseUint(id[1:], 10, 64)
	return err == nil
}

func positiveTmuxNumber(value string) bool {
	number, err := strconv.ParseUint(value, 10, 64)
	return err == nil && number > 0
}

func SwitchTmuxSession(ctx context.Context, runner Runner, target string) error {
	return runner.Run(ctx, "tmux", SwitchSessionArgs(target)...)
}

func AttachOrSwitch(ctx context.Context, runner Runner, target string) error {
	if os.Getenv("TMUX") != "" {
		return SwitchTmuxSession(ctx, runner, target)
	}
	return runner.Run(ctx, "tmux", AttachSessionArgs(target)...)
}
