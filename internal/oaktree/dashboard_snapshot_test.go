package oaktree

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func snapshotFixture(t *testing.T, dir string) {
	t.Helper()
	now := time.Now().UTC()
	older := now.Add(-time.Hour)
	records := map[string]any{
		"sessions/atlas.json":                Session{ID: "atlas", Root: "/synthetic/sample-project", Branch: "feature/example", Name: "Atlas", AgentStatus: AgentStatusWorking, AgentStatusUpdatedAt: &now, UpdatedAt: now, Todo: &TodoSummary{Total: 2, Completed: 1, InProgress: 1}, PR: &PRInfo{Found: true, Number: 42, Title: "Export the real dashboard", State: "OPEN", ChecksState: "pass", ReviewDecision: "APPROVED", RefreshedAt: now.Add(-3 * time.Minute)}},
		"sessions/cedar.json":                Session{ID: "cedar", Name: "Cedar", AgentStatus: AgentStatusQuestion, AgentStatusUpdatedAt: &older, UpdatedAt: now.Add(-time.Minute)},
		"sessions/birch.json":                Session{ID: "birch", Name: "Birch folded participant", AgentStatus: AgentStatusIdle, AgentStatusUpdatedAt: &now},
		"sessions/ready.json":                Session{ID: "ready", Name: "Ready session", AgentStatus: AgentStatusIdle, AgentStatusUpdatedAt: &now},
		"sessions/review.json":               Session{ID: "review", Name: "Review session", Tag: SessionTagWaitingReview, AgentStatusUpdatedAt: &now},
		"sessions/blocked.json":              Session{ID: "blocked", Name: "Blocked session", Tag: SessionTagBlocked, AgentStatusUpdatedAt: &now},
		"campfire.json":                      []CampfireMessage{{SourceSessionID: "atlas", At: now.Add(-time.Minute), Message: "Synthetic progress", Kind: "milestone"}},
		"coordination.json":                  []CoordinationGroup{{ID: "fixture-group", Name: "Snapshot team", OrganizerID: "atlas", Assignments: []CoordinationAssignment{{SessionID: "cedar"}, {SessionID: "birch"}}}},
		"dashboard.json":                     DashboardPreferences{CampfireHidden: true},
		filepath.Join("cache", "usage.json"): UsageCache{RefreshedAt: now},
		"office.json":                        map[string]any{"token": "private-fixture-not-for-export"},
	}
	for path, record := range records {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// Neither Office history nor authentication is input to a terminal snapshot.
	if err := os.WriteFile(filepath.Join(dir, "office-activity.json"), []byte("not JSON"), 0644); err != nil {
		t.Fatal(err)
	}
}

type snapshotFile struct {
	Data     string
	Mode     os.FileMode
	Modified time.Time
}

func snapshotTree(t *testing.T, root string) map[string]snapshotFile {
	t.Helper()
	tree := map[string]snapshotFile{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		data := ""
		if info.Mode().IsRegular() {
			raw, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			data = string(raw)
		}
		tree[path] = snapshotFile{data, info.Mode(), info.ModTime()}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestDashboardSnapshotReadOnlyNativeView(t *testing.T) {
	dir := t.TempDir()
	snapshotFixture(t, dir)
	bridgeDir := filepath.Join(dir, "office-bridges")
	if err := os.Mkdir(bridgeDir, 0700); err != nil {
		t.Fatal(err)
	}
	bridge, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(bridgeDir, strings.Repeat("a", 24)+".sock"), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	before := snapshotTree(t, dir)
	// No external command can run during state assembly or native View rendering.
	t.Setenv("PATH", t.TempDir())
	frozen, err := loadDashboardSnapshot(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	options := DashboardSnapshotOptions{Width: 2048, Height: 803, SessionID: "atlas"}
	rendered, err := renderDashboardSnapshot(frozen, options)
	if err != nil {
		t.Fatal(err)
	}
	plain := ansi.Strip(rendered)
	for _, want := range []string{"KANBAN", "QUESTION 1", "WORKING 1", "READY 2", "REVIEW 1", "BLOCKED 1", "Snapshot team", "folded", "PR #42", "CI PASS", "APPROVED", "KEYS", "attach", "needs you"} {
		if !strings.Contains(plain, want) {
			t.Errorf("native view missing %q", want)
		}
	}
	if strings.Contains(plain, "Birch folded participant") || strings.Contains(plain, "private-fixture") {
		t.Fatal("folded participant or private Office data rendered")
	}
	if !strings.Contains(rendered, "\x1b[") {
		t.Fatal("native ANSI colors missing")
	}
	// Compare the complete text with the actual production model, not a copy of its layout.
	native := NewDashboardModel(nil, Config{})
	native.kanbanView = true
	native.campfireHidden = true
	native.width = 240
	native.height = 38
	native.snapshotAt = frozen.Timestamp
	native.campfire = frozen.Campfire
	native.coordinationGroups = frozen.Groups
	native.usage = frozen.Usage
	native = native.withSessionsPreservingSelection(frozen.Sessions).withSelected("atlas").normalizeCoordinationSelection().syncStatusSeenAt()
	if plain != ansi.Strip(native.View().Content) {
		t.Fatal("export diverged from DashboardModel.View")
	}
	if !reflect.DeepEqual(before, snapshotTree(t, dir)) {
		t.Fatal("capture changed state contents, modes, timestamps or directories")
	}
	if len(frozen.Warnings) != 3 || !strings.Contains(frozen.Warnings[2], "1 session status") {
		t.Fatalf("staleness warnings: %v", frozen.Warnings)
	}
	bridge.SetDeadline(time.Now().Add(10 * time.Millisecond))
	conn, err := bridge.Accept()
	if err == nil {
		conn.Close()
		t.Fatal("capture contacted an agent")
	}
	// A later change cannot affect the frozen data or rendered relative ages.
	os.WriteFile(filepath.Join(dir, "sessions/atlas.json"), []byte(`{}`), 0644)
	again, err := renderDashboardSnapshot(frozen, options)
	if err != nil || again != rendered {
		t.Fatal("frozen render changed")
	}
}

func TestDashboardSnapshotMissingInvalidAndSelection(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "absent")
	frozen, err := loadDashboardSnapshot(context.Background(), dir)
	if err != nil || len(frozen.Sessions) != 0 {
		t.Fatalf("empty snapshot: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("read created state")
	}
	if _, err := renderDashboardSnapshot(frozen, DashboardSnapshotOptions{SessionID: "missing"}); err == nil {
		t.Fatal("unknown selection accepted")
	}
	for _, path := range []string{"campfire.json", "dashboard.json", filepath.Join("cache", "usage.json"), "sessions/broken.json"} {
		t.Run(path, func(t *testing.T) {
			dir := t.TempDir()
			full := filepath.Join(dir, path)
			os.MkdirAll(filepath.Dir(full), 0700)
			os.WriteFile(full, []byte(`not JSON`), 0600)
			if _, err := loadDashboardSnapshot(context.Background(), dir); err == nil {
				t.Fatal("invalid state accepted")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loadDashboardSnapshot(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestDashboardSnapshotANSIHTML(t *testing.T) {
	source := "\x1b[38;2;1;2;3;48;5;214;1m<&\x1b[0m界e\u0301\n\x1b[31mred\x1b[m plain\x1b]8;;https://invalid.example/secret\x1b\\link\x1b]8;;\x1b\\\x07\x1b[2J"
	markup := dashboardANSIHTML(source)
	for _, want := range []string{"color:#010203", "background:#ffaf00", "font-weight:700", "&lt;", "&amp;", "width:calc(var(--cw)*2)", "界", "e\u0301", "</div><div class=\"row\">"} {
		if !strings.Contains(markup, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"https://", "secret", "\x1b", "\x07", "<script"} {
		if strings.Contains(markup, bad) {
			t.Errorf("unsafe sequence retained: %q", bad)
		}
	}
	if markup := dashboardANSIHTML("\x1b[38:2::4:5:6mX"); !strings.Contains(markup, "color:#040506") {
		t.Fatal("colon truecolor lost")
	}
	for _, control := range []string{"\x9d8;;https://invalid.example/secret\x9c", "\x1bPsecret\x1b\\", "\x1b[?25l"} {
		if rendered := dashboardANSIHTML(control); strings.Contains(rendered, "secret") || strings.Contains(rendered, "\x1b") {
			t.Fatal("non-SGR control payload retained")
		}
	}
	attack := dashboardSnapshotHTML("KANBAN KEYS <img src=https://invalid.example onerror=alert(1)>", dashboardSnapshot{Timestamp: time.Now()})
	if strings.Contains(attack, "<img") || !strings.Contains(attack, "default-src 'none'") {
		t.Fatal("HTML injection or missing CSP")
	}
}

func writeSnapshotTestPNG(path string, width, height int, blank bool) error {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.NRGBA{uint8(x), uint8(y), uint8(x + y), 255}
			if blank {
				c = color.NRGBA{0, 0, 0, 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func TestDashboardSnapshotAtomicPublicationAndCleanup(t *testing.T) {
	for _, mode := range []string{"success", "failure", "blank", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, "overview.png")
			os.WriteFile(output, []byte("previous output"), 0600)
			frozen := dashboardSnapshot{Timestamp: time.Now().UTC(), Warnings: []string{"fixture"}}
			var workspace string
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			result, err := captureDashboardSnapshot(ctx, frozen, DashboardSnapshotOptions{Output: output, Width: 320, Height: 320}, "fixture HTML", func(ctx context.Context, work string, input dashboardCaptureInput) error {
				workspace = work
				if input.HTML != "fixture HTML" {
					t.Fatal("frozen HTML changed")
				}
				if mode == "failure" {
					return errors.New("fixture error")
				}
				if mode == "timeout" {
					cancel()
					return ctx.Err()
				}
				return writeSnapshotTestPNG(input.Output, input.Width, input.Height, mode == "blank")
			})
			if _, e := os.Stat(workspace); !os.IsNotExist(e) {
				t.Fatal("workspace leaked")
			}
			entries, e := os.ReadDir(dir)
			if e != nil || len(entries) != 1 {
				t.Fatal("temporary output leaked")
			}
			if mode == "success" {
				if err != nil || result.Path != output || !result.Timestamp.Equal(frozen.Timestamp) {
					t.Fatalf("publication: %+v %v", result, err)
				}
				info, _ := os.Stat(output)
				if info.Mode().Perm() != 0600 {
					t.Fatal("PNG not private")
				}
			} else {
				data, _ := os.ReadFile(output)
				if err == nil || string(data) != "previous output" {
					t.Fatalf("failed capture replaced output: %v", err)
				}
			}
		})
	}
}

func TestDashboardSnapshotOptionsAndPNGValidation(t *testing.T) {
	for _, o := range []DashboardSnapshotOptions{{}, {Output: "a.jpg", Width: 320, Height: 320, Timeout: time.Second}, {Output: "a.png", Width: 100, Height: 320, Timeout: time.Second}, {Output: "a.png", Width: 320, Height: 4097, Timeout: time.Second}, {Output: "a.png", Width: 320, Height: 320, Timeout: 3 * time.Minute}} {
		if validateDashboardSnapshotOptions(o) == nil {
			t.Fatalf("invalid options accepted: %+v", o)
		}
	}
	path := filepath.Join(t.TempDir(), "invalid.png")
	os.WriteFile(path, []byte("not a PNG"), 0600)
	if validateDashboardPNG(path, 320, 320) == nil {
		t.Fatal("invalid PNG accepted")
	}
	writeSnapshotTestPNG(path, 320, 320, false)
	if validateDashboardPNG(path, 400, 320) == nil {
		t.Fatal("wrong dimensions accepted")
	}
}

func TestDashboardSnapshotRunnerErrorsAndTimeout(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := runDashboardCapture(context.Background(), dir, dashboardCaptureInput{}); err == nil || !strings.Contains(err.Error(), "Node.js") {
		t.Fatalf("missing Node: %v", err)
	}
	node := filepath.Join(dir, "node")
	os.WriteFile(node, []byte("#!/bin/sh\nprintf dependency\nprintf private-content >&2\nexit 1\n"), 0700)
	if err := runDashboardCapture(context.Background(), dir, dashboardCaptureInput{HTML: "private-content"}); err == nil || strings.Contains(err.Error(), "private-content") || !strings.Contains(err.Error(), "Playwright") {
		t.Fatalf("dependency: %v", err)
	}
	os.WriteFile(node, []byte("#!/bin/sh\ntrap 'exit 1' TERM\nwhile :; do /bin/sleep 0.05; done\n"), 0700)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := runDashboardCapture(ctx, dir, dashboardCaptureInput{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
}

func TestDashboardSnapshotBrowser(t *testing.T) {
	if os.Getenv("OAK_TREE_SNAPSHOT_BROWSER") != "1" {
		t.Skip("optional sandboxed browser check with external NODE_PATH")
	}
	dir := t.TempDir()
	snapshotFixture(t, dir)
	before := snapshotTree(t, dir)
	frozen, err := loadDashboardSnapshot(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{2048, 803}, {1440, 1100}, {390, 844}} {
		t.Run(strconv.Itoa(size[0]), func(t *testing.T) {
			options := DashboardSnapshotOptions{Width: size[0], Height: size[1], SessionID: "atlas"}
			content, err := renderDashboardSnapshot(frozen, options)
			if err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(t.TempDir(), "snapshot.png")
			work := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			if err := runDashboardCapture(ctx, work, dashboardCaptureInput{HTML: dashboardSnapshotHTML(content, frozen), Output: output, Width: size[0], Height: size[1]}); err != nil {
				t.Fatal(err)
			}
			if err := validateDashboardPNG(output, size[0], size[1]); err != nil {
				t.Fatal(err)
			}
			leftovers, _ := os.ReadDir(work)
			if len(leftovers) > 0 {
				t.Fatal("browser profile leaked")
			}
			if preview := os.Getenv("OAK_TREE_SNAPSHOT_PREVIEW_DIR"); preview != "" {
				raw, _ := os.ReadFile(output)
				if err := os.WriteFile(filepath.Join(preview, "dashboard-"+strconv.Itoa(size[0])+".png"), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	if !reflect.DeepEqual(before, snapshotTree(t, dir)) {
		t.Fatal("browser capture changed source fixture")
	}
}

func TestDashboardSnapshotBrowserRejectsBlankTerminal(t *testing.T) {
	if os.Getenv("OAK_TREE_SNAPSHOT_BROWSER") != "1" {
		t.Skip("optional sandboxed browser check")
	}
	for _, content := range []string{"<html><body>not a dashboard</body></html>", strings.Replace(dashboardSnapshotHTML("KANBAN KEYS", dashboardSnapshot{Timestamp: time.Now()}), "#terminal{", "#terminal{display:none;", 1)} {
		t.Run(strconv.Itoa(len(content)), func(t *testing.T) {
			work := t.TempDir()
			output := filepath.Join(t.TempDir(), "failed.png")
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			err := runDashboardCapture(ctx, work, dashboardCaptureInput{HTML: content, Output: output, Width: 640, Height: 640})
			if err == nil || !strings.Contains(err.Error(), "terminal rendering") {
				t.Fatalf("blank terminal accepted: %v", err)
			}
			if _, err := os.Stat(output); !os.IsNotExist(err) {
				t.Fatal("failed capture wrote PNG")
			}
			leftovers, _ := os.ReadDir(work)
			if len(leftovers) > 0 {
				t.Fatal("failed browser profile leaked")
			}
		})
	}
}
