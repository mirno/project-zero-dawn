package events

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type registeredHandler struct {
	name    string
	handler Handler
}

type Bus struct {
	mu       sync.RWMutex
	handlers map[EventType][]registeredHandler
}

var eventCounter uint64

func NewBus() *Bus {
	return &Bus{
		handlers: make(map[EventType][]registeredHandler),
	}
}

func (b *Bus) Subscribe(eventType EventType, name string, handler Handler) error {
	if b == nil {
		return errors.New("bus is nil")
	}
	if eventType == "" {
		return errors.New("event type is required")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("handler name is required")
	}
	if handler == nil {
		return errors.New("handler function is required")
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], registeredHandler{
		name:    name,
		handler: handler,
	})
	return nil
}

func (b *Bus) Publish(ctx context.Context, evt Event) PublishReport {
	evt = normalizeEvent(evt)
	handlers := b.handlersFor(evt.Type)

	results := make([]HandlerResult, 0, len(handlers))
	for _, h := range handlers {
		started := time.Now()
		err := h.handler(ctx, evt)
		result := HandlerResult{
			Name:           h.name,
			DurationMillis: time.Since(started).Milliseconds(),
		}
		if err != nil {
			result.Error = err.Error()
		}
		results = append(results, result)
	}

	return PublishReport{
		Event:          evt,
		HandlerResults: results,
	}
}

func (b *Bus) handlersFor(eventType EventType) []registeredHandler {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var out []registeredHandler
	if specific := b.handlers[eventType]; len(specific) > 0 {
		out = append(out, specific...)
	}
	if wildcard := b.handlers[AnyEvent]; len(wildcard) > 0 {
		out = append(out, wildcard...)
	}
	return out
}

func normalizeEvent(evt Event) Event {
	if evt.ID == "" {
		seq := atomic.AddUint64(&eventCounter, 1)
		evt.ID = fmt.Sprintf("%d-%d", time.Now().UTC().UnixNano(), seq)
	}
	if evt.Source == "" {
		evt.Source = "unspecified"
	}
	if evt.TimeUTC.IsZero() {
		evt.TimeUTC = time.Now().UTC()
	}
	if evt.Payload == nil {
		evt.Payload = map[string]string{}
	}
	return evt
}
