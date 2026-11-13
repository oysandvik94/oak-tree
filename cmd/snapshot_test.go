package cmd

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/oysandvik94/oak-tree/internal/oaktree"
)

func TestDashboardSnapshotCommandPlacement(t *testing.T) {
	command, _, err := rootCmd.Find([]string{"snapshot"})
	if err != nil || command.Name() != "snapshot" {
		t.Fatal("dashboard snapshot is not a root command")
	}
	for _, command := range newOfficeCommand().Commands() {
		if command.Name() == "snapshot" {
			t.Fatal("mistaken gym export remains available")
		}
	}
}

func TestDashboardSnapshotCommandValidation(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	for _, args := range [][]string{{}, {"--output", "example.jpg"}, {"--output", "example.png", "--width", "1"}, {"--output", "example.png", "--timeout", "3m"}, {"unexpected"}} {
		command := newSnapshotCommand()
		command.SilenceErrors = true
		command.SilenceUsage = true
		var out bytes.Buffer
		command.SetOut(&out)
		command.SetErr(&out)
		command.SetArgs(args)
		if err := command.Execute(); err == nil {
			t.Fatalf("invalid arguments accepted: %v", args)
		}
	}
	if _, err := os.Stat(os.Getenv("XDG_STATE_HOME")); !os.IsNotExist(err) {
		t.Fatal("validation wrote state")
	}
}

func TestDashboardSnapshotCommandBrowserJSON(t *testing.T) {
	if os.Getenv("OAK_TREE_SNAPSHOT_BROWSER") != "1" {
		t.Skip("optional sandboxed browser check")
	}
	root := t.TempDir()
	state := filepath.Join(root, "absent-state")
	t.Setenv("XDG_STATE_HOME", state)
	output := filepath.Join(root, "empty.png")
	command := newSnapshotCommand()
	command.SilenceErrors = true
	command.SilenceUsage = true
	var stdout bytes.Buffer
	command.SetOut(&stdout)
	command.SetArgs([]string{"--output", output, "--width", "640", "--height", "640"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	var result oaktree.DashboardSnapshotResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("stdout is not one JSON object: %v", err)
	}
	if result.Path != output || result.Timestamp.IsZero() || len(result.Warnings) == 0 {
		t.Fatalf("result contract: %+v", result)
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("command created state or installed extensions")
	}
	f, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	config, err := png.DecodeConfig(f)
	if err != nil || config.Width != 640 || config.Height != 640 {
		t.Fatalf("PNG contract: %+v %v", config, err)
	}
}
