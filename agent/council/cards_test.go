package council

import (
	"testing"

	"github.com/chenhg5/cc-connect/core"
)

func TestRenderCouncilNavCardHomeShowsMembersAndChairman(t *testing.T) {
	turn := &TurnState{
		UserQuery: "什么是 LLM Council?",
		Members: []MemberBlock{
			{ID: "minimax-m3", Name: "MiniMax M3", Response: "成员 A 观点", Excerpt: "成员 A 观点", OK: true},
			{ID: "deepseek-v4-flash", Name: "DeepSeek V4 Flash", Response: "成员 B 观点", Excerpt: "成员 B 观点", OK: true},
		},
		Chairman: ChairmanBlock{
			Name:     "DeepSeek V4 Pro",
			Response: "主席综合结论",
		},
		AggregateRankings: []AggregateRank{
			{Model: "DeepSeek V4 Flash", AverageRank: 1},
			{Model: "MiniMax M3", AverageRank: 2},
		},
	}

	card := renderCouncilNavCard("nav:/council/home", turn, 200)
	if card == nil {
		t.Fatal("expected card")
	}
	text := card.RenderText()
	for _, want := range []string{"MiniMax M3", "DeepSeek V4 Flash", "主席综合结论", "综合排名"} {
		if !contains(text, want) {
			t.Fatalf("card text missing %q: %s", want, text)
		}
	}
}

func TestRenderMemberDetailCard(t *testing.T) {
	turn := &TurnState{
		Members: []MemberBlock{
			{ID: "minimax-m3", Name: "MiniMax M3", Response: "完整成员回答"},
		},
	}
	card := renderCouncilNavCard("nav:/council/stage1/minimax-m3", turn, 200)
	text := card.RenderText()
	if !contains(text, "完整成员回答") {
		t.Fatalf("expected member detail, got: %s", text)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (needle == "" || stringIndex(haystack, needle) >= 0)
}

func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestCouncilAgentRenderCouncilCard(t *testing.T) {
	agent, err := New(map[string]any{"base_url": "http://127.0.0.1:8002"})
	if err != nil {
		t.Fatal(err)
	}
	a := agent.(*Agent)
	a.storeTurn("feishu:chat:user", &TurnState{
		Chairman: ChairmanBlock{Name: "DeepSeek V4 Pro", Response: "ok"},
	})
	card := a.RenderCouncilCard("nav:/council/chairman", "feishu:chat:user")
	if card == nil {
		t.Fatal("expected card")
	}
	if !contains(card.RenderText(), "ok") {
		t.Fatalf("unexpected card: %s", card.RenderText())
	}
}

var _ core.CouncilCardRenderer = (*Agent)(nil)
