package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type CommandHook struct {
	Name       string
	EventType  EventType
	Command    string
	Timeout    time.Duration
	WorkingDir string
}

func (h CommandHook) Register(bus *Bus) error {
	if bus == nil {
		return errors.New("bus is nil")
	}
	if strings.TrimSpace(h.Command) == "" {
		return errors.New("hook command is required")
	}
	if strings.TrimSpace(h.Name) == "" {
		return errors.New("hook name is required")
	}
	eventType := h.EventType
	if eventType == "" {
		eventType = AnyEvent
	}
	return bus.Subscribe(eventType, h.Name, h.Handler())
}

func (h CommandHook) Handler() Handler {
	return func(ctx context.Context, evt Event) error {
		timeout := h.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		cmdCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		payload, err := json.Marshal(evt)
		if err != nil {
			return fmt.Errorf("marshal event payload: %w", err)
		}

		cmd := exec.CommandContext(cmdCtx, "bash", "-lc", h.Command)
		cmd.Stdin = bytes.NewReader(payload)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if h.WorkingDir != "" {
			cmd.Dir = h.WorkingDir
		}

		runErr := cmd.Run()
		if cmdCtx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("hook command timed out after %s", timeout)
		}
		if runErr != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = runErr.Error()
			}
			return fmt.Errorf("hook command failed: %s", msg)
		}
		return nil
	}
}
