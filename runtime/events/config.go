package events

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type HookConfig struct {
	Hooks []HookSpec `json:"hooks"`
}

type HookSpec struct {
	Name           string `json:"name"`
	EventType      string `json:"event_type"`
	Command        string `json:"command"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

func LoadHookConfig(path string) (HookConfig, error) {
	var cfg HookConfig
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read hook config: %w", err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("decode hook config: %w", err)
	}
	return cfg, nil
}

func RegisterConfiguredHooks(bus *Bus, cfg HookConfig, workingDir string) error {
	for _, hook := range cfg.Hooks {
		eventType := EventType(strings.TrimSpace(hook.EventType))
		if eventType == "" {
			eventType = AnyEvent
		}
		commandHook := CommandHook{
			Name:       strings.TrimSpace(hook.Name),
			EventType:  eventType,
			Command:    strings.TrimSpace(hook.Command),
			Timeout:    time.Duration(hook.TimeoutSeconds) * time.Second,
			WorkingDir: workingDir,
		}
		if err := commandHook.Register(bus); err != nil {
			return fmt.Errorf("register hook %q: %w", hook.Name, err)
		}
	}
	return nil
}
