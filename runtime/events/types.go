package events

import (
	"context"
	"time"
)

type EventType string

const (
	AnyEvent EventType = "*"

	EventRunStarted      EventType = "run.started"
	EventPlanWritten     EventType = "packet.plan.written"
	EventBuildWritten    EventType = "packet.build.written"
	EventRiskWritten     EventType = "packet.risk.written"
	EventDecisionWritten EventType = "packet.decision.written"
	EventRunCompleted    EventType = "run.completed"
)

type Event struct {
	ID      string            `json:"id"`
	Type    EventType         `json:"type"`
	Source  string            `json:"source"`
	TimeUTC time.Time         `json:"time_utc"`
	Payload map[string]string `json:"payload,omitempty"`
}

type Handler func(ctx context.Context, evt Event) error

type HandlerResult struct {
	Name           string `json:"name"`
	DurationMillis int64  `json:"duration_millis"`
	Error          string `json:"error,omitempty"`
}

type PublishReport struct {
	Event          Event           `json:"event"`
	HandlerResults []HandlerResult `json:"handler_results"`
}

func (r PublishReport) HasErrors() bool {
	for _, result := range r.HandlerResults {
		if result.Error != "" {
			return true
		}
	}
	return false
}
