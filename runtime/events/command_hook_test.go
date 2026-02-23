package events

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCommandHookWritesEventPayload(t *testing.T) {
	tmpDir := t.TempDir()
	outFile := filepath.Join(tmpDir, "event.json")
	command := "cat > " + outFile

	hook := CommandHook{
		Name:       "capture",
		EventType:  EventPlanWritten,
		Command:    command,
		Timeout:    3 * time.Second,
		WorkingDir: tmpDir,
	}

	bus := NewBus()
	if err := hook.Register(bus); err != nil {
		t.Fatalf("register hook: %v", err)
	}

	report := bus.Publish(context.Background(), Event{
		Type:    EventPlanWritten,
		Source:  "test",
		Payload: map[string]string{"task": "demo"},
	})
	if report.HasErrors() {
		t.Fatalf("expected no hook errors, got %+v", report.HandlerResults)
	}

	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read captured file: %v", err)
	}
	var evt Event
	if err := json.Unmarshal(raw, &evt); err != nil {
		t.Fatalf("decode captured event: %v", err)
	}
	if evt.Type != EventPlanWritten {
		t.Fatalf("expected event type %q, got %q", EventPlanWritten, evt.Type)
	}
	if evt.Payload["task"] != "demo" {
		t.Fatalf("expected payload task=demo, got %#v", evt.Payload)
	}
}

func TestCommandHookErrorPath(t *testing.T) {
	hook := CommandHook{
		Name:      "fail",
		EventType: EventBuildWritten,
		Command:   "echo hook-failed >&2; exit 7",
		Timeout:   3 * time.Second,
	}

	bus := NewBus()
	if err := hook.Register(bus); err != nil {
		t.Fatalf("register hook: %v", err)
	}

	report := bus.Publish(context.Background(), Event{
		Type:   EventBuildWritten,
		Source: "test",
	})
	if !report.HasErrors() {
		t.Fatalf("expected errors for failing hook")
	}
}
