package council

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/chenhg5/cc-connect/core"
)

func init() {
	core.RegisterAgent("council", New)
}

// Agent calls a local llm-council HTTP service for multi-model deliberation.
type Agent struct {
	baseURL            string
	memberPreviewChars int
	httpTimeout        time.Duration

	turnsMu sync.RWMutex
	turns   map[string]*TurnState
}

func New(opts map[string]any) (core.Agent, error) {
	baseURL, _ := opts["base_url"].(string)
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8002"
	}

	preview := 500
	switch v := opts["member_preview_chars"].(type) {
	case int:
		preview = v
	case int64:
		preview = int(v)
	case float64:
		preview = int(v)
	}

	timeout := 10 * time.Minute
	switch v := opts["timeout_secs"].(type) {
	case int:
		if v > 0 {
			timeout = time.Duration(v) * time.Second
		}
	case int64:
		if v > 0 {
			timeout = time.Duration(v) * time.Second
		}
	case float64:
		if v > 0 {
			timeout = time.Duration(v) * time.Second
		}
	}

	return &Agent{
		baseURL:            baseURL,
		memberPreviewChars: preview,
		httpTimeout:        timeout,
		turns:              make(map[string]*TurnState),
	}, nil
}

func (a *Agent) Name() string { return "council" }

func (a *Agent) ComposeIMSessionKey(platformSessionKey, localSessionID string) string {
	return IMSessionKey(platformSessionKey, localSessionID)
}

func (a *Agent) StartSession(ctx context.Context, sessionID string) (core.AgentSession, error) {
	return newCouncilSession(a, ctx, sessionID), nil
}

func (a *Agent) ListSessions(_ context.Context) ([]core.AgentSessionInfo, error) {
	return nil, nil
}

func (a *Agent) Stop() error { return nil }

func (a *Agent) storeTurn(sessionKey string, turn *TurnState) {
	if sessionKey == "" || turn == nil {
		return
	}
	a.turnsMu.Lock()
	a.turns[sessionKey] = turn
	a.turnsMu.Unlock()
}

func (a *Agent) loadTurn(sessionKey string) *TurnState {
	a.turnsMu.RLock()
	defer a.turnsMu.RUnlock()
	return a.turns[sessionKey]
}

// RenderCouncilCard implements core.CouncilCardRenderer.
func (a *Agent) RenderCouncilCard(action, sessionKey string) *core.Card {
	turn := a.loadTurn(sessionKey)
	if turn == nil {
		return core.NewCard().
			Title("LLM Council", "grey").
			Markdown("暂无审议记录。请先向 Council 提问。").
			Build()
	}
	return renderCouncilNavCard(action, turn, a.memberPreviewChars)
}

func memberPreview(content string, limit int) string {
	content = strings.TrimSpace(content)
	if limit <= 0 {
		limit = 500
	}
	runes := []rune(content)
	if len(runes) <= limit {
		return content
	}
	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}

func slugify(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "member"
	}
	return out
}

func councilActionPath(parts ...string) string {
	return "nav:/council/" + strings.Join(parts, "/")
}

func chairmanTitle(name string) string {
	if strings.TrimSpace(name) == "" {
		return "主席结论"
	}
	return fmt.Sprintf("主席结论 · %s", name)
}
