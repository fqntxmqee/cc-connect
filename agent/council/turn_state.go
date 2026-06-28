package council

import "time"

type MemberBlock struct {
	ID            string
	Name          string
	Response      string
	Excerpt       string
	PeerReview    string
	FullRanking   string
	Elapsed       int
	OK            bool
	AverageRank   float64
}

type ChairmanBlock struct {
	ID       string
	Name     string
	Response string
	Excerpt  string
}

type AggregateRank struct {
	Model         string  `json:"model"`
	AverageRank   float64 `json:"average_rank"`
	RankingsCount int     `json:"rankings_count"`
}

type TurnState struct {
	UserQuery         string
	Members           []MemberBlock
	Chairman          ChairmanBlock
	AggregateRankings []AggregateRank
	CompletedAt       time.Time
}

type memberEvent struct {
	MemberID string `json:"member_id"`
	Name     string `json:"name"`
}

type memberResult struct {
	MemberID  string `json:"member_id"`
	Name      string `json:"name"`
	Response  string `json:"response"`
	Excerpt   string `json:"excerpt"`
	ElapsedMS int    `json:"elapsed_ms"`
	OK        bool   `json:"ok"`
	Error     string `json:"error"`
}

type peerReviewEvent struct {
	MemberID string `json:"member_id"`
	Name     string `json:"name"`
	Ranking  string `json:"ranking"`
	Excerpt  string `json:"excerpt"`
}

type stage2Payload struct {
	Reviews  []map[string]any `json:"reviews"`
	Metadata struct {
		AggregateRankings []AggregateRank `json:"aggregate_rankings"`
	} `json:"metadata"`
}

type chairmanResult struct {
	Name     string `json:"name"`
	MemberID string `json:"member_id"`
	Response string `json:"response"`
	Excerpt  string `json:"excerpt"`
}

type completePayload struct {
	Stage1   []map[string]any `json:"stage1"`
	Stage2   []map[string]any `json:"stage2"`
	Stage3   map[string]any   `json:"stage3"`
	Metadata struct {
		AggregateRankings []AggregateRank `json:"aggregate_rankings"`
	} `json:"metadata"`
}

func (t *TurnState) UpsertMember(block MemberBlock) {
	for i, existing := range t.Members {
		if existing.ID == block.ID || existing.Name == block.Name {
			block.PeerReview = existing.PeerReview
			block.FullRanking = existing.FullRanking
			block.AverageRank = existing.AverageRank
			t.Members[i] = block
			return
		}
	}
	t.Members = append(t.Members, block)
}

func (t *TurnState) SetPeerReview(name, excerpt, full string) {
	for i, member := range t.Members {
		if member.Name == name {
			t.Members[i].PeerReview = excerpt
			t.Members[i].FullRanking = full
			return
		}
	}
}

func (t *TurnState) ApplyComplete(payload completePayload) {
	if len(payload.Metadata.AggregateRankings) > 0 {
		t.AggregateRankings = payload.Metadata.AggregateRankings
	}
	for _, rank := range t.AggregateRankings {
		for i, member := range t.Members {
			if member.Name == rank.Model {
				t.Members[i].AverageRank = rank.AverageRank
			}
		}
	}
	if payload.Stage3 != nil {
		if name, ok := payload.Stage3["model"].(string); ok {
			t.Chairman.Name = name
		}
		if response, ok := payload.Stage3["response"].(string); ok && response != "" {
			t.Chairman.Response = response
		}
	}
	t.CompletedAt = time.Now()
}

func (t *TurnState) MemberBySlug(slug string) *MemberBlock {
	for i := range t.Members {
		if t.Members[i].ID == slug || slugify(t.Members[i].Name) == slug {
			return &t.Members[i]
		}
	}
	return nil
}
