package events

import (
	"context"
	"errors"
	"testing"
)

func TestPublishInvokesSpecificAndWildcardHandlers(t *testing.T) {
	bus := NewBus()
	var seen []string

	if err := bus.Subscribe(EventPlanWritten, "specific", func(ctx context.Context, evt Event) error {
		seen = append(seen, "specific")
		return nil
	}); err != nil {
		t.Fatalf("subscribe specific: %v", err)
	}

	if err := bus.Subscribe(AnyEvent, "wildcard", func(ctx context.Context, evt Event) error {
		seen = append(seen, "wildcard")
		return nil
	}); err != nil {
		t.Fatalf("subscribe wildcard: %v", err)
	}

	report := bus.Publish(context.Background(), Event{
		Type:   EventPlanWritten,
		Source: "test",
	})

	if len(report.HandlerResults) != 2 {
		t.Fatalf("expected 2 handler results, got %d", len(report.HandlerResults))
	}
	if len(seen) != 2 || seen[0] != "specific" || seen[1] != "wildcard" {
		t.Fatalf("unexpected handler invocation order: %#v", seen)
	}
}

func TestPublishCapturesErrors(t *testing.T) {
	bus := NewBus()
	expectedErr := errors.New("boom")

	if err := bus.Subscribe(EventBuildWritten, "failing", func(ctx context.Context, evt Event) error {
		return expectedErr
	}); err != nil {
		t.Fatalf("subscribe failing: %v", err)
	}

	report := bus.Publish(context.Background(), Event{
		Type:   EventBuildWritten,
		Source: "test",
	})
	if !report.HasErrors() {
		t.Fatal("expected report to contain errors")
	}
	if got := report.HandlerResults[0].Error; got == "" {
		t.Fatal("expected error string to be set")
	}
}

func TestPublishNormalizesEvent(t *testing.T) {
	bus := NewBus()
	report := bus.Publish(context.Background(), Event{
		Type: EventRiskWritten,
	})

	if report.Event.ID == "" {
		t.Fatal("expected event ID to be set")
	}
	if report.Event.Source == "" {
		t.Fatal("expected event source to be set")
	}
	if report.Event.TimeUTC.IsZero() {
		t.Fatal("expected event timestamp to be set")
	}
}
