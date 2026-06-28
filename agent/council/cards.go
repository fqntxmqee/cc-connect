package council

import (
	"fmt"
	"strings"

	"github.com/chenhg5/cc-connect/core"
)

func formatChairmanSection(chairman ChairmanBlock, preview int) string {
	var b strings.Builder
	b.WriteString("## ")
	b.WriteString(chairmanTitle(chairman.Name))
	b.WriteString("\n\n")
	body := chairman.Response
	if body == "" {
		body = chairman.Excerpt
	}
	b.WriteString(memberPreview(body, preview*2))
	return b.String()
}

func formatFinalCardMarkdown(turn *TurnState, preview int) string {
	var b strings.Builder
	b.WriteString("## 成员独立意见\n\n")
	for _, member := range turn.Members {
		b.WriteString("### ")
		b.WriteString(member.Name)
		if member.Elapsed > 0 {
			fmt.Fprintf(&b, " · %dms", member.Elapsed)
		}
		b.WriteString("\n\n")
		content := member.Response
		if content == "" {
			content = member.Excerpt
		}
		b.WriteString(memberPreview(content, preview))
		b.WriteString("\n\n")
		if member.PeerReview != "" {
			b.WriteString("> 互评摘要：")
			b.WriteString(member.PeerReview)
			b.WriteString("\n\n")
		}
	}

	if len(turn.AggregateRankings) > 0 {
		b.WriteString("## 综合排名\n\n")
		for i, rank := range turn.AggregateRankings {
			fmt.Fprintf(&b, "%d. **%s** · 平均名次 %.2f\n", i+1, rank.Model, rank.AverageRank)
		}
		b.WriteString("\n")
	}

	b.WriteString("---\n\n")
	b.WriteString(formatChairmanSection(turn.Chairman, preview))
	b.WriteString("\n\n")
	b.WriteString("使用卡片按钮可查看各成员全文与互评详情。")
	return b.String()
}

func renderCouncilNavCard(action string, turn *TurnState, preview int) *core.Card {
	path := strings.TrimPrefix(action, "nav:")
	path = strings.TrimPrefix(path, "act:")
	path = strings.TrimPrefix(path, "/council")
	path = strings.Trim(path, "/")

	switch {
	case path == "" || path == "home":
		return renderHomeCard(turn, preview)
	case path == "stage1":
		return renderStage1Card(turn, preview, "")
	case strings.HasPrefix(path, "stage1/"):
		return renderMemberDetailCard(turn, strings.TrimPrefix(path, "stage1/"))
	case path == "stage2":
		return renderStage2Card(turn, preview)
	case path == "chairman":
		return renderChairmanCard(turn, preview)
	default:
		return renderHomeCard(turn, preview)
	}
}

func renderHomeCard(turn *TurnState, preview int) *core.Card {
	builder := core.NewCard().Title("LLM Council", "blue")
	if turn.UserQuery != "" {
		builder.Markdownf("**议题：** %s", memberPreview(turn.UserQuery, 180))
		builder.Divider()
	}

	builder.Markdown("### 成员独立意见")
	for _, member := range turn.Members {
		content := memberPreview(member.Response, preview)
		if content == "" {
			content = "_暂无内容_"
		}
		builder.Markdownf("**%s**\n%s", member.Name, content)
	}

	if len(turn.AggregateRankings) > 0 {
		builder.Divider().Markdown("### 综合排名")
		for i, rank := range turn.AggregateRankings {
			builder.Markdownf("%d. **%s** · %.2f", i+1, rank.Model, rank.AverageRank)
		}
	}

	builder.Divider().Markdown("### " + chairmanTitle(turn.Chairman.Name))
	chairmanBody := turn.Chairman.Response
	if chairmanBody == "" {
		chairmanBody = turn.Chairman.Excerpt
	}
	builder.Markdown(memberPreview(chairmanBody, preview*2))

	buttons := []core.CardButton{
		core.DefaultBtn("各模型全文", councilActionPath("stage1")),
		core.DefaultBtn("互评详情", councilActionPath("stage2")),
		core.PrimaryBtn("主席全文", councilActionPath("chairman")),
	}
	return builder.ButtonsEqual(buttons...).Build()
}

func renderStage1Card(turn *TurnState, preview int, focus string) *core.Card {
	builder := core.NewCard().Title("成员独立意见", "wathet").
		Buttons(core.DefaultBtn("← 返回", councilActionPath("home")))
	for _, member := range turn.Members {
		slug := member.ID
		if slug == "" {
			slug = slugify(member.Name)
		}
		label := member.Name
		if focus != "" && slug == focus {
			label += " · 当前"
		}
		builder.ListItem(
			memberPreview(member.Response, preview),
			label,
			councilActionPath("stage1", slug),
		)
	}
	return builder.Build()
}

func renderMemberDetailCard(turn *TurnState, slug string) *core.Card {
	member := turn.MemberBySlug(slug)
	if member == nil {
		return core.NewCard().Title("成员详情", "grey").Markdown("未找到该成员记录。").Build()
	}
	builder := core.NewCard().
		Title(member.Name, "turquoise").
		Buttons(core.DefaultBtn("← 返回成员列表", councilActionPath("stage1"))).
		Divider().
		Markdown(member.Response)
	if member.FullRanking != "" {
		builder.Divider().Markdown("### 互评全文\n" + member.FullRanking)
	}
	return builder.Build()
}

func renderStage2Card(turn *TurnState, preview int) *core.Card {
	builder := core.NewCard().Title("成员互评", "orange").
		Buttons(core.DefaultBtn("← 返回", councilActionPath("home")))
	if len(turn.AggregateRankings) > 0 {
		builder.Markdown("### 综合排名")
		for i, rank := range turn.AggregateRankings {
			builder.Markdownf("%d. **%s** · 平均名次 %.2f", i+1, rank.Model, rank.AverageRank)
		}
		builder.Divider()
	}
	for _, member := range turn.Members {
		body := member.FullRanking
		if body == "" {
			body = member.PeerReview
		}
		if body == "" {
			continue
		}
		builder.Markdownf("**%s**\n%s", member.Name, memberPreview(body, preview*2))
		builder.Divider()
	}
	return builder.Build()
}

func renderChairmanCard(turn *TurnState, preview int) *core.Card {
	body := turn.Chairman.Response
	if body == "" {
		body = turn.Chairman.Excerpt
	}
	return core.NewCard().
		Title(chairmanTitle(turn.Chairman.Name), "purple").
		Buttons(core.DefaultBtn("← 返回", councilActionPath("home"))).
		Divider().
		Markdown(body).
		Build()
}
