package realtime

import (
	"context"
	"time"

	"company-okr-system/internal/service"
	"company-okr-system/internal/tenantctx"
)

// WSNotifier 实现 service.Notifier，通过 WebSocket Hub 推送实时事件。
type WSNotifier struct {
	hub *Hub
}

func NewNotifier(hub *Hub) *WSNotifier { return &WSNotifier{hub: hub} }

// eventFrom 把当前租户上下文的 org_id 绑定到事件上，使 Hub 仅投递给同组织连接。
// 缺失租户上下文时返回 OrgID 为空的事件，Hub 会 fail-closed 丢弃，避免跨组织泄露。
func eventFrom(ctx context.Context, ev Event) Event {
	if orgID, ok := tenantctx.OrgFrom(ctx); ok {
		ev.OrgID = orgID
	}
	return ev
}

func (n *WSNotifier) NotifyKRUpdate(ctx context.Context, krID string, value float64) {
	n.hub.Publish(eventFrom(ctx, Event{
		Type:      "kr_update",
		RefID:     krID,
		Value:     value,
		Timestamp: time.Now(),
	}))
}

// NotifyComment 推送评论事件。actorUserID 为评论作者，mentionedUserID 为被 @ 提及者（空表示无定向提及）。
func (n *WSNotifier) NotifyComment(ctx context.Context, targetType, targetID, actorUserID, mentionedUserID, content string) {
	n.hub.Publish(eventFrom(ctx, Event{
		Type:        "comment",
		RefID:       targetID,
		ActorID:     actorUserID,
		MentionedID: mentionedUserID,
		Summary:     content,
		Timestamp:   time.Now(),
	}))
}

// NotifyLike 推送点赞事件。
func (n *WSNotifier) NotifyLike(ctx context.Context, targetType, targetID, actorUserID string) {
	n.hub.Publish(eventFrom(ctx, Event{
		Type:      "like",
		RefID:     targetID,
		ActorID:   actorUserID,
		Timestamp: time.Now(),
	}))
}

// SendWeeklySummary 推送周报汇总事件（summary 携带聚合文本；邮件由 scheduler 触发）。
// 调用方（scheduler）须传入绑定到具体组织的 ctx，否则 Hub 会丢弃该事件。
func (n *WSNotifier) SendWeeklySummary(ctx context.Context, summary string) {
	n.hub.Publish(eventFrom(ctx, Event{
		Type:      "weekly_summary",
		Summary:   summary,
		Timestamp: time.Now(),
	}))
}

// 确保实现接口
var _ service.Notifier = (*WSNotifier)(nil)
