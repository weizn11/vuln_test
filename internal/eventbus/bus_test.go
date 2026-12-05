package eventbus

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestBusPublishesToConcurrentTopicSubscribers(t *testing.T) {
	bus := New()
	if Default() == nil || Default() != Default() {
		t.Fatal("default bus must be a stable pointer")
	}
	var first, second atomic.Int64
	unsubscribe := bus.Subscribe("document.labels.changed", func(event Event) {
		if event.WorkspaceID == "ws-test" && event.DocumentID == "doc-test" {
			first.Add(1)
		}
	})
	bus.Subscribe("document.labels.changed", func(event Event) {
		second.Add(1)
	})
	bus.Subscribe("document.updated", func(event Event) {
		t.Error("handler received an event from another topic")
	})

	const publications = 40
	var wg sync.WaitGroup
	for index := 0; index < publications; index++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.Publish(Event{
				Topic: "document.labels.changed", WorkspaceID: "ws-test", DocumentID: "doc-test",
			})
		}()
	}
	wg.Wait()
	if first.Load() != publications || second.Load() != publications {
		t.Fatalf("got subscriber counts %d and %d, want %d", first.Load(), second.Load(), publications)
	}

	unsubscribe()
	unsubscribe()
	bus.Publish(Event{Topic: "document.labels.changed", WorkspaceID: "ws-test", DocumentID: "doc-test"})
	if first.Load() != publications || second.Load() != publications+1 {
		t.Fatalf("unsubscribe delivered unexpected counts %d and %d", first.Load(), second.Load())
	}
}
