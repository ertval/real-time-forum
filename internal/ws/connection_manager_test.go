// internal/ws/connection_manager_test.go
//
// Direct unit tests for the public Hub API used by the chat hot path.
// Dead-coverage methods (SetCallbacks, GetOnlineUserIDs, GetConnectionCount)
// were removed as part of issue #62; the behavioural contract below is the
// supported surface.
package ws

import (
	"encoding/json"
	"testing"
)

func TestHub_Add_FirstConnection(t *testing.T) {
	h := NewHub()
	c, first := h.Add(1, nil)
	if !first {
		t.Fatal("first Add should report firstConnection=true")
	}
	if !h.IsUserOnline(1) {
		t.Fatal("user should be online after Add")
	}
	h.Remove(1, c)
	if h.IsUserOnline(1) {
		t.Fatal("user should be offline after last Remove")
	}
}

func TestHub_Remove_ReturnsRemaining(t *testing.T) {
	h := NewHub()
	c1, _ := h.Add(42, nil)
	c2, _ := h.Add(42, nil)

	if rem := h.Remove(42, c1); rem != 1 {
		t.Fatalf("expected 1 remaining, got %d", rem)
	}
	if rem := h.Remove(42, c2); rem != 0 {
		t.Fatalf("expected 0 remaining, got %d", rem)
	}
}

func TestHub_SendToUser_OfflineError(t *testing.T) {
	h := NewHub()
	if err := h.SendToUser(99, []byte("x")); err == nil {
		t.Fatal("expected ErrUserOffline for an offline user")
	}
}

func TestHub_BroadcastPresenceUpdate_Enqueues(t *testing.T) {
	h := NewHub()
	c, _ := h.Add(7, nil)

	h.BroadcastPresenceUpdate(7, true)

	select {
	case msg := <-c.Send:
		var wsm WSMessage
		if err := json.Unmarshal(msg, &wsm); err != nil {
			t.Fatalf("invalid presence json: %v", err)
		}
		if wsm.Type != "presence.update" {
			t.Fatalf("expected presence.update, got %s", wsm.Type)
		}
	default:
		t.Fatal("expected a presence.update on the client send channel")
	}
}
