package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"company-okr-system/internal/tenantctx"
	"go.uber.org/zap"
)

// TestHubRoutesTenantEventsOnlyToMatchingClients exercises concurrent publishers
// against two live tenant subscriptions. Events must never cross the organization boundary.
func TestHubRoutesTenantEventsOnlyToMatchingClients(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := NewHub(zap.NewNop())
	clientA := &Client{hub: hub, orgID: "org-a", send: make(chan []byte, 8)}
	clientB := &Client{hub: hub, orgID: "org-b", send: make(chan []byte, 8)}
	hub.clients[clientA] = struct{}{}
	hub.clients[clientB] = struct{}{}
	go hub.Run(ctx)

	notifier := NewNotifier(hub)
	var publishers sync.WaitGroup
	for _, orgID := range []string{"org-a", "org-b"} {
		orgID := orgID
		for i := 0; i < 2; i++ {
			i := i
			publishers.Add(1)
			go func() {
				defer publishers.Done()
				notifier.NotifyKRUpdate(tenantctx.WithOrg(ctx, orgID), fmt.Sprintf("%s-kr-%d", orgID, i), float64(i+1))
			}()
		}
	}
	publishers.Wait()

	assertOnlyOrganizationEvents(t, clientA.send, "org-a", 2)
	assertOnlyOrganizationEvents(t, clientB.send, "org-b", 2)
}

func assertOnlyOrganizationEvents(t *testing.T, events <-chan []byte, orgID string, want int) {
	t.Helper()
	for i := 0; i < want; i++ {
		select {
		case raw := <-events:
			var event Event
			if err := json.Unmarshal(raw, &event); err != nil {
				t.Fatalf("decode realtime event: %v", err)
			}
			if !strings.HasPrefix(event.RefID, orgID+"-") {
				t.Fatalf("organization %s received another organization's event: %+v", orgID, event)
			}
		case <-time.After(time.Second):
			t.Fatalf("organization %s received only %d of %d expected events", orgID, i, want)
		}
	}
}

// TestHubFailClosedOnMissingTenantContext pins the fail-closed guarantee: an
// event produced without a tenant context (OrgID empty) must not be delivered
// to any client, and a client that itself has no organization must not receive
// any event. This prevents a misrouted/system-context event from leaking to
// every tenant when the broadcast filter cannot establish a tenant match.
func TestHubFailClosedOnMissingTenantContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := NewHub(zap.NewNop())
	clientA := &Client{hub: hub, orgID: "org-a", send: make(chan []byte, 8)}
	clientNoOrg := &Client{hub: hub, orgID: "", send: make(chan []byte, 8)}
	hub.clients[clientA] = struct{}{}
	hub.clients[clientNoOrg] = struct{}{}
	go hub.Run(ctx)

	notifier := NewNotifier(hub)
	// Event published with a plain (system) context → no OrgID.
	notifier.NotifyKRUpdate(context.Background(), "leak-kr", 1)

	// org-a must not receive the untenantable event.
	select {
	case raw := <-clientA.send:
		t.Fatalf("org-a received an event with no tenant context: %s", raw)
	case <-time.After(200 * time.Millisecond):
		// expected: nothing delivered
	}
	// An untenantable client must not receive org-a events either.
	notifier.NotifyKRUpdate(tenantctx.WithOrg(ctx, "org-a"), "org-a-kr", 2)
	select {
	case raw := <-clientNoOrg.send:
		t.Fatalf("untenantable client received an event: %s", raw)
	case <-time.After(200 * time.Millisecond):
		// expected: nothing delivered
	}
}
