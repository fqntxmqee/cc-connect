package council

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/chenhg5/cc-connect/core"
)

type councilSession struct {
	agent      *Agent
	ctx        context.Context
	cancel     context.CancelFunc
	events     chan core.Event
	alive      atomic.Bool
	sessionKey atomic.Value // string

	mu sync.Mutex
}

func newCouncilSession(agent *Agent, ctx context.Context, sessionID string) *councilSession {
	sessionCtx, cancel := context.WithCancel(ctx)
	s := &councilSession{
		agent:  agent,
		ctx:    sessionCtx,
		cancel: cancel,
		events: make(chan core.Event, 128),
	}
	s.alive.Store(true)
	if sessionID != "" {
		s.sessionKey.Store(sessionID)
	}
	return s
}

func (s *councilSession) SetInteractiveSessionKey(sessionKey string) {
	if strings.TrimSpace(sessionKey) != "" {
		s.sessionKey.Store(sessionKey)
	}
}

func (s *councilSession) Send(prompt string, _ []core.ImageAttachment, _ []core.FileAttachment) error {
	if !s.alive.Load() {
		return fmt.Errorf("council session is closed")
	}

	sessionKey, _ := s.sessionKey.Load().(string)
	if sessionKey == "" {
		return fmt.Errorf("council: missing interactive session key")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	turn := &TurnState{UserQuery: prompt}
	s.agent.storeTurn(sessionKey, turn)

	s.events <- core.Event{Type: core.EventThinking, Content: "LLM Council 开始审议…"}

	if err := s.streamCouncilTurn(sessionKey, prompt, turn); err != nil {
		s.events <- core.Event{Type: core.EventError, Error: err, Content: err.Error()}
		return err
	}

	chairman := strings.TrimSpace(turn.Chairman.Response)
	if chairman == "" {
		chairman = "未能生成主席结论，请稍后重试。"
	}

	s.events <- core.Event{
		Type:    core.EventText,
		Content: formatFinalCardMarkdown(turn, s.agent.memberPreviewChars),
		Done:    true,
	}
	s.events <- core.Event{Type: core.EventResult, Content: chairman}
	return nil
}

func (s *councilSession) streamCouncilTurn(sessionKey, prompt string, turn *TurnState) error {
	endpoint := fmt.Sprintf("%s/api/im/sessions/%s/messages/stream",
		s.agent.baseURL,
		url.PathEscape(sessionKey),
	)

	body, err := json.Marshal(map[string]string{"content": prompt})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(s.ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	client := &http.Client{Timeout: s.agent.httpTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("council backend request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("council backend status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		var event sseEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			slog.Debug("council: skip malformed SSE frame", "error", err)
			continue
		}
		if err := s.handleSSEEvent(event, turn); err != nil {
			return err
		}
	}
	return scanner.Err()
}

type sseEvent struct {
	Type    string          `json:"type"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (s *councilSession) handleSSEEvent(event sseEvent, turn *TurnState) error {
	switch event.Type {
	case "stage1_start":
		s.events <- core.Event{Type: core.EventThinking, Content: "成员独立作答中…"}
		return nil
	case "stage1_member_start":
		var data memberEvent
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return nil
		}
		s.events <- core.Event{
			Type:     core.EventToolUse,
			ToolName: data.Name,
			ToolInput: "独立意见",
		}
		return nil
	case "stage1_member_complete":
		var data memberResult
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return nil
		}
		block := MemberBlock{
			ID:       data.MemberID,
			Name:     data.Name,
			Response: data.Response,
			Excerpt:  data.Excerpt,
			Elapsed:  data.ElapsedMS,
			OK:       data.OK,
		}
		turn.UpsertMember(block)
		result := data.Excerpt
		if result == "" && !data.OK {
			result = "未能获取该成员回答"
		}
		s.events <- core.Event{
			Type:       core.EventToolResult,
			ToolName:   data.Name,
			ToolResult: result,
			ToolStatus: memberStatus(data.OK),
		}
		return nil
	case "stage2_start":
		s.events <- core.Event{Type: core.EventThinking, Content: "成员互评中…"}
		return nil
	case "stage2_member_complete":
		var data peerReviewEvent
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return nil
		}
		turn.SetPeerReview(data.Name, data.Excerpt, data.Ranking)
		s.events <- core.Event{
			Type:       core.EventToolResult,
			ToolName:   data.Name + " · 互评",
			ToolResult: data.Excerpt,
			ToolStatus: "completed",
		}
		return nil
	case "stage2_complete":
		var data stage2Payload
		if err := json.Unmarshal(event.Data, &data); err == nil {
			turn.AggregateRankings = data.Metadata.AggregateRankings
		}
		return nil
	case "stage3_start":
		s.events <- core.Event{Type: core.EventThinking, Content: "主席合成结论中…"}
		return nil
	case "stage3_complete":
		var data chairmanResult
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return nil
		}
		turn.Chairman = ChairmanBlock{
			Name:     data.Name,
			ID:       data.MemberID,
			Response: data.Response,
			Excerpt:  data.Excerpt,
		}
		if data.Response != "" {
			s.events <- core.Event{
				Type:    core.EventText,
				Content: formatChairmanSection(turn.Chairman, s.agent.memberPreviewChars),
			}
		}
		return nil
	case "complete":
		var data completePayload
		if err := json.Unmarshal(event.Data, &data); err == nil {
			turn.ApplyComplete(data)
		}
		return nil
	case "error":
		if event.Message != "" {
			return fmt.Errorf("%s", event.Message)
		}
		return fmt.Errorf("council backend error")
	default:
		return nil
	}
}

func memberStatus(ok bool) string {
	if ok {
		return "completed"
	}
	return "failed"
}

func (s *councilSession) RespondPermission(string, core.PermissionResult) error {
	return fmt.Errorf("council agent does not support permissions")
}

func (s *councilSession) Events() <-chan core.Event { return s.events }

func (s *councilSession) CurrentSessionID() string {
	if v, ok := s.sessionKey.Load().(string); ok {
		return v
	}
	return ""
}

func (s *councilSession) Alive() bool { return s.alive.Load() }

func (s *councilSession) Close() error {
	if !s.alive.CompareAndSwap(true, false) {
		return nil
	}
	s.cancel()
	return nil
}
