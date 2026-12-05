// Package eventbus provides in-process topic publication for application events.
package eventbus

import (
	"context"
	"sync"
)

// Event describes a change made within a workspace.
type Event struct {
	Topic       string
	WorkspaceID string
	DocumentID  string
	ActorID     string
	Data        map[string]any
}

// Handler receives an event.
type Handler func(Event)

// ContextHandler receives an event and the context of its publisher.
type ContextHandler func(context.Context, Event)

type subscription struct {
	id      uint64
	handler ContextHandler
}

// Bus dispatches events to a stable snapshot of topic subscribers.
// Handlers run synchronously and are never called while the bus lock is held.
type Bus struct {
	mu          sync.RWMutex
	nextID      uint64
	subscribers map[string][]subscription
}

// New creates an independent event bus.
func New() *Bus {
	return &Bus{subscribers: make(map[string][]subscription)}
}

// NewBus creates an independent event bus.
func NewBus() *Bus {
	return New()
}

var defaultBus = New()

// Default returns the process-wide event bus.
func Default() *Bus {
	return defaultBus
}

// Subscribe registers a topic handler and returns an idempotent unsubscribe function.
func (b *Bus) Subscribe(topic string, handler Handler) (unsubscribe func()) {
	if handler == nil {
		return func() {}
	}
	return b.SubscribeContext(topic, func(_ context.Context, event Event) { handler(event) })
}

// SubscribeContext registers a context-aware topic handler.
func (b *Bus) SubscribeContext(topic string, handler ContextHandler) (unsubscribe func()) {
	if b == nil || topic == "" || handler == nil {
		return func() {}
	}
	b.mu.Lock()
	if b.subscribers == nil {
		b.subscribers = make(map[string][]subscription)
	}
	b.nextID++
	id := b.nextID
	b.subscribers[topic] = append(b.subscribers[topic], subscription{id: id, handler: handler})
	b.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			items := b.subscribers[topic]
			for index, item := range items {
				if item.id != id {
					continue
				}
				items = append(items[:index], items[index+1:]...)
				if len(items) == 0 {
					delete(b.subscribers, topic)
				} else {
					b.subscribers[topic] = items
				}
				return
			}
		})
	}
}

// Publish delivers event to each subscriber registered for its string topic.
func (b *Bus) Publish(event Event) {
	b.PublishContext(context.Background(), event)
}

// PublishContext delivers event with the publisher's context.
func (b *Bus) PublishContext(ctx context.Context, event Event) {
	if b == nil || event.Topic == "" {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	b.mu.RLock()
	items := b.subscribers[event.Topic]
	handlers := make([]ContextHandler, len(items))
	for index, item := range items {
		handlers[index] = item.handler
	}
	b.mu.RUnlock()
	for _, handler := range handlers {
		handler(ctx, event)
	}
}
