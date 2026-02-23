package events

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndRegisterHookConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "hooks.json")
	content := `{
  "hooks": [
    {
      "name": "all-events",
      "event_type": "*",
      "command": "cat > /dev/null",
      "timeout_seconds": 5
    }
  ]
}`
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadHookConfig(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if len(cfg.Hooks) != 1 {
		t.Fatalf("expected 1 hook, got %d", len(cfg.Hooks))
	}

	bus := NewBus()
	if err := RegisterConfiguredHooks(bus, cfg, tmpDir); err != nil {
		t.Fatalf("register hooks: %v", err)
	}

	report := bus.Publish(t.Context(), Event{Type: EventRunStarted, Source: "test"})
	if report.HasErrors() {
		t.Fatalf("expected no errors, got %+v", report.HandlerResults)
	}
}
