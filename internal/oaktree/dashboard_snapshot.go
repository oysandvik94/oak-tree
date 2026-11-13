package oaktree

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

//go:embed dashboard_snapshot.cjs
var dashboardCaptureScript string

type DashboardSnapshotOptions struct {
	Output        string
	Width, Height int
	Timeout       time.Duration
	SessionID     string
}

type DashboardSnapshotResult struct {
	Path      string    `json:"path"`
	Timestamp time.Time `json:"timestamp"`
	Warnings  []string  `json:"warnings"`
}

type dashboardSnapshot struct {
	Sessions    []Session
	Campfire    []CampfireMessage
	Groups      []CoordinationGroup
	Preferences DashboardPreferences
	Usage       UsageCache
	Timestamp   time.Time
	Warnings    []string
}

// Normal Store reads chmod files or create directories; export must not use them.
func readDashboardSnapshotFiles(ctx context.Context, stateDir string) (map[string][]byte, error) {
	files := map[string][]byte{}
	entries, err := os.ReadDir(filepath.Join(stateDir, "sessions"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("could not read snapshot sessions")
	}
	paths := []string{"campfire.json", "coordination.json", "dashboard.json", filepath.Join("cache", "usage.json")}
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			paths = append(paths, filepath.Join("sessions", entry.Name()))
		}
	}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(filepath.Join(stateDir, path))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, errors.New("could not read snapshot state")
		}
		files[path] = data
	}
	return files, nil
}

func assembleDashboardSnapshot(files map[string][]byte, now time.Time) (dashboardSnapshot, error) {
	snapshot := dashboardSnapshot{Timestamp: now.UTC(), Warnings: []string{
		"Frozen persisted state; not live. No agents, tmux, git or GitHub were contacted.",
		"Git working-tree status is unavailable; PR and usage use persisted caches only. Off-screen cards may be clipped.",
	}}
	for path, data := range files {
		var target any
		switch path {
		case "campfire.json":
			target = &snapshot.Campfire
		case "coordination.json":
			target = &snapshot.Groups
		case "dashboard.json":
			target = &snapshot.Preferences
		case filepath.Join("cache", "usage.json"):
			target = &snapshot.Usage
		default:
			var session Session
			if err := json.Unmarshal(data, &session); err != nil {
				return dashboardSnapshot{}, errors.New("invalid snapshot session data")
			}
			snapshot.Sessions = append(snapshot.Sessions, session)
			continue
		}
		if err := json.Unmarshal(data, target); err != nil {
			return dashboardSnapshot{}, errors.New("invalid snapshot state data")
		}
	}
	// Match Store.ListSessions before the dashboard's own stable bucket ordering.
	sort.Slice(snapshot.Sessions, func(i, j int) bool {
		a, b := snapshot.Sessions[i], snapshot.Sessions[j]
		if a.UpdatedAt.Equal(b.UpdatedAt) {
			if a.CreatedAt.Equal(b.CreatedAt) {
				return a.ID < b.ID
			}
			return a.CreatedAt.After(b.CreatedAt)
		}
		return a.UpdatedAt.After(b.UpdatedAt)
	})
	stale := 0
	for _, session := range snapshot.Sessions {
		if session.AgentStatusUpdatedAt == nil || now.Sub(*session.AgentStatusUpdatedAt) > 10*time.Minute {
			stale++
		}
	}
	if stale > 0 {
		snapshot.Warnings = append(snapshot.Warnings, fmt.Sprintf("%d session status records are older than 10 minutes or have no timestamp.", stale))
	}
	return snapshot, nil
}

func loadDashboardSnapshot(ctx context.Context, stateDir string) (dashboardSnapshot, error) {
	// Files are individually atomic, not a cross-file transaction. Never create locks.
	previous, err := readDashboardSnapshotFiles(ctx, stateDir)
	if err != nil {
		return dashboardSnapshot{}, err
	}
	for range 3 {
		current, err := readDashboardSnapshotFiles(ctx, stateDir)
		if err != nil {
			return dashboardSnapshot{}, err
		}
		if maps.EqualFunc(previous, current, bytes.Equal) {
			return assembleDashboardSnapshot(current, time.Now())
		}
		previous = current
	}
	return dashboardSnapshot{}, errors.New("dashboard state is changing; retry the snapshot")
}

var dashboardSnapshotRenderMu sync.Mutex

func renderDashboardSnapshot(snapshot dashboardSnapshot, options DashboardSnapshotOptions) (string, error) {
	// This CLI renders no live TUI. Scope lipgloss v1's process-wide profile to View.
	dashboardSnapshotRenderMu.Lock()
	defer dashboardSnapshotRenderMu.Unlock()
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(profile)
	model := NewDashboardModel(nil, Config{})
	model.kanbanView = true
	model.campfireHidden = snapshot.Preferences.CampfireHidden
	model.statusSeenAt = maps.Clone(snapshot.Preferences.StatusSeenAt)
	model.campfire = snapshot.Campfire
	model.coordinationGroups = snapshot.Groups
	model.usage = snapshot.Usage
	model.snapshotAt = snapshot.Timestamp
	model.width = max(100, int(float64(options.Width-32)/8.4))
	model.height = max(24, (options.Height-110)/18)
	model = model.withSessionsPreservingSelection(snapshot.Sessions)
	if options.SessionID != "" {
		found := false
		for _, session := range model.sessions {
			if session.ID == options.SessionID {
				found = true
				break
			}
		}
		if !found {
			return "", errors.New("snapshot selected session was not found")
		}
		model = model.withSelected(options.SessionID)
	}
	// These helpers only mutate the detached model when svc is nil. Never run Init,
	// Update, a Bubble Tea program, timers, PR refresh commands or a service runner.
	model = model.normalizeCoordinationSelection().syncStatusSeenAt()
	return model.View().Content, nil
}

func validateDashboardSnapshotOptions(options DashboardSnapshotOptions) error {
	if options.Output == "" || strings.ToLower(filepath.Ext(options.Output)) != ".png" {
		return errors.New("snapshot output must be a PNG path")
	}
	if options.Width < 320 || options.Width > 4096 || options.Height < 320 || options.Height > 4096 {
		return errors.New("snapshot dimensions must be between 320 and 4096 pixels")
	}
	if options.Timeout <= 0 || options.Timeout > 2*time.Minute {
		return errors.New("snapshot timeout must be greater than zero and at most 2 minutes")
	}
	return nil
}

func CaptureDashboardSnapshot(ctx context.Context, stateDir string, options DashboardSnapshotOptions) (DashboardSnapshotResult, error) {
	if err := validateDashboardSnapshotOptions(options); err != nil {
		return DashboardSnapshotResult{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, options.Timeout)
	defer cancel()
	snapshot, err := loadDashboardSnapshot(ctx, stateDir)
	if err != nil {
		return DashboardSnapshotResult{}, err
	}
	content, err := renderDashboardSnapshot(snapshot, options)
	if err != nil {
		return DashboardSnapshotResult{}, err
	}
	return captureDashboardSnapshot(ctx, snapshot, options, dashboardSnapshotHTML(content, snapshot), runDashboardCapture)
}

type dashboardCaptureInput struct {
	HTML   string `json:"html"`
	Output string `json:"output"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type dashboardCaptureRunner func(context.Context, string, dashboardCaptureInput) error

func captureDashboardSnapshot(ctx context.Context, snapshot dashboardSnapshot, options DashboardSnapshotOptions, html string, run dashboardCaptureRunner) (DashboardSnapshotResult, error) {
	output, err := filepath.Abs(options.Output)
	if err != nil {
		return DashboardSnapshotResult{}, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(output), ".oak-snapshot-*.png")
	if err != nil {
		return DashboardSnapshotResult{}, errors.New("could not create snapshot output; check its parent directory")
	}
	tmpPath := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpPath)
	work, err := os.MkdirTemp("", "oak-dashboard-capture-*")
	if err != nil {
		return DashboardSnapshotResult{}, errors.New("could not create capture workspace")
	}
	defer os.RemoveAll(work)
	if err := run(ctx, work, dashboardCaptureInput{HTML: html, Output: tmpPath, Width: options.Width, Height: options.Height}); err != nil {
		return DashboardSnapshotResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return DashboardSnapshotResult{}, fmt.Errorf("snapshot capture timed out or was cancelled: %w", err)
	}
	if err := validateDashboardPNG(tmpPath, options.Width, options.Height); err != nil {
		return DashboardSnapshotResult{}, err
	}
	if err := os.Chmod(tmpPath, 0600); err != nil {
		return DashboardSnapshotResult{}, err
	}
	if err := os.Rename(tmpPath, output); err != nil {
		return DashboardSnapshotResult{}, errors.New("could not publish snapshot PNG")
	}
	return DashboardSnapshotResult{Path: output, Timestamp: snapshot.Timestamp, Warnings: snapshot.Warnings}, nil
}

func runDashboardCapture(ctx context.Context, work string, input dashboardCaptureInput) error {
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	child := exec.CommandContext(ctx, "node", "-e", dashboardCaptureScript)
	child.Stdin = bytes.NewReader(data)
	child.Env = append(os.Environ(), "TMPDIR="+work, "DEBUG=", "PWDEBUG=0")
	child.Cancel = func() error { return child.Process.Signal(syscall.SIGTERM) }
	child.WaitDelay = 5 * time.Second
	// Never expose browser diagnostics or private dashboard content.
	var status bytes.Buffer
	child.Stdout = &status
	if err := child.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("snapshot capture timed out or was cancelled: %w", ctx.Err())
		}
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("snapshot requires Node.js and an externally installed Playwright/Chromium")
		}
		switch strings.TrimSpace(status.String()) {
		case "dependency":
			return errors.New("snapshot requires externally installed Playwright and its matching Chromium; set NODE_PATH (no downloads are performed)")
		case "browser":
			return errors.New("snapshot browser could not start with its sandbox enabled; check Chromium dependencies and sandbox support")
		case "render":
			return errors.New("snapshot terminal rendering failed; no PNG was published")
		default:
			return errors.New("snapshot capture failed; no PNG was published")
		}
	}
	return nil
}

func validateDashboardPNG(path string, width, height int) error {
	file, err := os.Open(path)
	if err != nil {
		return errors.New("snapshot PNG is missing")
	}
	defer file.Close()
	config, err := png.DecodeConfig(file)
	if err != nil || config.Width != width || config.Height != height {
		return errors.New("snapshot PNG has invalid dimensions or format")
	}
	if _, err := file.Seek(0, 0); err != nil {
		return err
	}
	img, err := png.Decode(file)
	if err != nil {
		return errors.New("snapshot PNG is invalid")
	}
	colors := map[uint32]bool{}
	for y := 0; y < height; y += max(1, height/100) {
		for x := 0; x < width; x += max(1, width/100) {
			r, g, b, a := img.At(x, y).RGBA()
			if a != 0 {
				colors[(r>>8)<<16|(g>>8)<<8|(b>>8)] = true
			}
		}
	}
	if len(colors) < 16 {
		return errors.New("snapshot PNG is blank")
	}
	return nil
}
