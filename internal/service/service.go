package service

import (
	"context"

	"company-okr-system/internal/models"
	"company-okr-system/internal/repository"
)

// NotificationContext derives the context handed to notification ports. It
// detaches cancellation so a recipient (e.g. a notifier that cancels on send
// failure) cannot propagate that cancel back into the scheduler batch loop —
// one organization's notification must not be able to abort its siblings.
func NotificationContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return context.WithoutCancel(ctx)
}

// Services 聚合所有业务 service，便于依赖注入。
type Services struct {
	Auth      *AuthService
	Period    *PeriodService
	Objective *ObjectiveService
	KR        *KeyResultService
	Comment   *CommentService
	Like      *LikeService
	Review    *ReviewService
	Dashboard *DashboardService
	Activity  *ActivityService
	Org       *OrgService
}

// New 构造所有 service。
func New(repo repository.Repository, deps Deps) *Services {
	auth := NewAuthService(repo, deps.JWT, deps.Password)
	period := NewPeriodService(repo, deps.Audit)
	obj := NewObjectiveService(repo, deps.Audit, auth)
	kr := NewKeyResultService(repo, deps.Audit, deps.Notifier, auth)
	comment := NewCommentService(repo, deps.Audit, deps.Notifier)
	like := NewLikeService(repo, deps.Audit, deps.Notifier)
	review := NewReviewService(repo, deps.Audit)
	dash := NewDashboardService(repo)
	act := NewActivityService(repo)
	org := NewOrgService(repo, deps.Audit)
	return &Services{
		Auth: auth, Period: period, Objective: obj, KR: kr,
		Comment: comment, Like: like, Review: review, Dashboard: dash, Activity: act,
		Org: org,
	}
}

// Deps service 共享的外部依赖。
type Deps struct {
	JWT      JWTIssuer
	Password PasswordHasher
	Audit    AuditRecorder
	Notifier Notifier
	Repo     repository.Repository
}

// --- 端口接口（端口适配器模式，便于替换实现） ---

// JWTIssuer 签发/解析 Token。
type JWTIssuer interface {
	Issue(userID, email, role, orgID string) (string, error)
	Parse(tokenStr string) (*Principal, error)
}

// PasswordHasher 密码哈希。
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Check(plain, hash string) bool
}

// AuditRecorder 操作日志记录器。
type AuditRecorder interface {
	Record(ctx context.Context, userID, action, resource, resourceID, detail string)
}

// PermissionChecker 权限判定端口。由 AuthService 实现，注入给需要细粒度所有权的 service。
// 同包定义，避免 AuthService 与 ObjectiveService/KRService 互相 import 产生循环。
type PermissionChecker interface {
	CanManageObjective(ctx context.Context, userID string, obj *models.Objective) bool
}

// Notifier 通知推送（关注者推送、周报汇总）。
type Notifier interface {
	// SendWeeklySummary receives a context already detached from the batch
	// cancellation chain, so a cancel inside one organization's send cannot
	// propagate to its siblings in the scheduler batch.
	NotifyKRUpdate(ctx context.Context, krID string, value float64)
	NotifyComment(ctx context.Context, targetType, targetID, actorUserID, mentionedUserID, content string)
	NotifyLike(ctx context.Context, targetType, targetID, actorUserID string)
	SendWeeklySummary(ctx context.Context, summary string)
}

// NoopNotifier 默认空实现，避免未接入第三方时 nil。
type NoopNotifier struct{}

func (NoopNotifier) NotifyKRUpdate(context.Context, string, float64)                       {}
func (NoopNotifier) NotifyComment(context.Context, string, string, string, string, string) {}
func (NoopNotifier) NotifyLike(context.Context, string, string, string)                    {}
func (NoopNotifier) SendWeeklySummary(context.Context, string)                             {}
