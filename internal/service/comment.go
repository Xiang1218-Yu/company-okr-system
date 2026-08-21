package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
)

var mentionRe = regexp.MustCompile(`@([\w.\-]+)`)

type CommentService struct {
	repo     repository.Repository
	audit    AuditRecorder
	notifier Notifier
}

func NewCommentService(repo repository.Repository, audit AuditRecorder, notifier Notifier) *CommentService {
	return &CommentService{repo: repo, audit: audit, notifier: notifier}
}

type CommentInput struct {
	TargetType string
	TargetID   string
	Content    string
	ParentID   *string
}

// resolveMentions 解析评论中的 @handle 为被提及用户。匹配顺序：先尝试按 handle 作为完整邮箱精确查询；
// 否则在全部用户中按邮箱本地部分（@ 前部分）或用户名匹配。
func (s *CommentService) resolveMentions(ctx context.Context, content string) ([]string, error) {
	ctx = PreserveContext(ctx)
	handles := mentionRe.FindAllStringSubmatch(content, -1)
	if len(handles) == 0 {
		return nil, nil
	}
	// 尝试精确邮箱命中（@handle 直接是邮箱）。
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	byEmailLocal := make(map[string]string, len(users))
	byName := make(map[string]string, len(users))
	for _, u := range users {
		local := u.Email
		if i := strings.IndexByte(u.Email, '@'); i > 0 {
			local = u.Email[:i]
		}
		byEmailLocal[strings.ToLower(local)] = u.ID
		byName[strings.ToLower(u.Name)] = u.ID
	}
	var mentioned []string
	for _, h := range handles {
		handle := strings.ToLower(h[1])
		var uid string
		// 1) handle 即邮箱本地部分
		if id, ok := byEmailLocal[handle]; ok {
			uid = id
		}
		// 2) handle 即用户名
		if uid == "" {
			if id, ok := byName[handle]; ok {
				uid = id
			}
		}
		// 3) handle 形似完整邮箱但不在库（外部成员）—— 忽略，不产生定向提及
		if uid != "" {
			mentioned = append(mentioned, uid)
		}
	}
	return mentioned, nil
}

// Create 创建评论，并解析 @提及 成员（按邮箱本地部分或用户名匹配），推送通知。
// 事件 actor 为评论作者，被提及者 userID 经 mentionedUserID 传递。
func (s *CommentService) Create(ctx context.Context, in CommentInput, userID string) (*models.Comment, error) {
	t := models.CommentTarget(strings.ToLower(in.TargetType))
	if t != models.CommentTargetObjective && t != models.CommentTargetKR {
		return nil, errors.New("invalid target_type")
	}
	if in.TargetID == "" {
		return nil, errors.New("target_id required")
	}
	if strings.TrimSpace(in.Content) == "" {
		return nil, errors.New("content required")
	}
	c := &models.Comment{
		ID:         idutil.NewID(),
		TargetType: t,
		TargetID:   in.TargetID,
		UserID:     userID,
		Content:    in.Content,
		ParentID:   in.ParentID,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.CreateComment(ctx, c); err != nil {
		return nil, err
	}
	// 解析 @ 提及并逐个推送（actor=评论作者，mentionedUserID=被提及者）。
	// 目录查询失败必须沿链路冒泡给调用方，不能降级为普通评论通知或成功结果。
	mentioned, err := s.resolveMentions(ctx, in.Content)
	if err != nil {
		return nil, err
	}
	if len(mentioned) > 0 {
		// 至少推一条聚合事件；对每个被提及者都发，前端可按 mentioned_id 高亮。
		for _, mid := range mentioned {
			s.notifier.NotifyComment(ctx, string(t), in.TargetID, userID, mid, in.Content)
		}
	} else {
		s.notifier.NotifyComment(ctx, string(t), in.TargetID, userID, "", in.Content)
	}
	s.audit.Record(ctx, userID, "create", "comment", c.ID, "")
	return c, nil
}

func (s *CommentService) List(ctx context.Context, targetType, targetID string) ([]*models.Comment, error) {
	return s.repo.ListComments(ctx, models.CommentTarget(targetType), targetID)
}
