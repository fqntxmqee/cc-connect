package council

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestResetIMSession_ClearsTurnAndCallsBackend(t *testing.T) {
	var mu sync.Mutex
	var deletedKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		mu.Lock()
		deletedKey = r.URL.Path
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	agent, err := New(map[string]any{"base_url": srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	a := agent.(*Agent)
	imKey := "feishu:chat::cc:s1"
	a.storeTurn(imKey, &TurnState{UserQuery: "hello"})

	if err := a.ResetIMSession(context.Background(), imKey); err != nil {
		t.Fatalf("ResetIMSession: %v", err)
	}
	if a.loadTurn(imKey) != nil {
		t.Fatal("expected in-memory turn cleared")
	}
	mu.Lock()
	got := deletedKey
	mu.Unlock()
	want := "/api/im/sessions/feishu:chat::cc:s1"
	if got != want {
		t.Fatalf("DELETE path = %q, want %q", got, want)
	}
}

func TestResetIMSession_EmptyKeyNoOp(t *testing.T) {
	agent, err := New(map[string]any{"base_url": "http://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	a := agent.(*Agent)
	if err := a.ResetIMSession(context.Background(), "  "); err != nil {
		t.Fatalf("empty key should no-op: %v", err)
	}
}
