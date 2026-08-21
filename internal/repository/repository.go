package repository

import (
	"context"
	"errors"
	"time"

	"company-okr-system/internal/models"
)

// ErrNotFound 表示请求的记录不存在。各实现统一返回此错误。
var ErrNotFound = errors.New("record not found")

// ErrInvalidObjectiveParent 表示目标的父目标引用无效（缺失或不存在）。
var ErrInvalidObjectiveParent = errors.New("invalid objective parent")

// ErrCrossPeriodParent 表示目标试图挂载到不同周期的父目标下。
// 持久化层（SQLite）在写入时以此为最后防线，业务层映射为 service.ErrCrossPeriodParent。
var ErrCrossPeriodParent = errors.New("parent objective must be in the same period")

// Repository 数据持久化统一接口。每个子接口负责一种聚合根。
// 设计目的：数据库可替换（SQLite ↔ PostgreSQL），业务层只依赖接口。
type Repository interface {
	UserRepository
	TeamRepository
	OrganizationRepository
	PeriodRepository
	ObjectiveRepository
	KeyResultRepository
	KRUpdateRepository
	CommentRepository
	LikeRepository
	ReviewRepository
	ActivityRepository
	AuditRepository
	CustomFieldRepository

	// WithinTx 在事务中执行 fn，传入事务化的 Repository。
	WithinTx(ctx context.Context, fn func(Repository) error) error
	// Backup 用 VACUUM INTO 将数据库导出为一份一致性副本到 path。仅 *sql.DB 支持写连接。
	Backup(ctx context.Context, path string) error
	Close() error
}

// UserRepository 用户持久化。
type UserRepository interface {
	CreateUser(ctx context.Context, u *models.User) error
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context) ([]*models.User, error)
	UpdateUser(ctx context.Context, u *models.User) error
}

// TeamRepository 团队/部门持久化。
type TeamRepository interface {
	CreateTeam(ctx context.Context, t *models.Team) error
	GetTeam(ctx context.Context, id string) (*models.Team, error)
	ListTeams(ctx context.Context) ([]*models.Team, error)
}

// OrganizationRepository 组织持久化。
type OrganizationRepository interface {
	CreateOrganization(ctx context.Context, o *models.Organization) error
	ListOrganizations(ctx context.Context) ([]*models.Organization, error)    // org-scoped：返回当前租户组织
	ListAllOrganizations(ctx context.Context) ([]*models.Organization, error) // System 旁路：全部组织（调度器）
	GetOrganizationByID(ctx context.Context, id string) (*models.Organization, error)
	GetOrganizationByDomain(ctx context.Context, domain string) (*models.Organization, error) // 登录/注册按邮箱域名发现租户，全局查询
}

// PeriodRepository 周期持久化。
type PeriodRepository interface {
	CreatePeriod(ctx context.Context, p *models.Period) error
	GetPeriod(ctx context.Context, id string) (*models.Period, error)
	ListPeriods(ctx context.Context) ([]*models.Period, error)
	GetCurrentPeriod(ctx context.Context) (*models.Period, error)
	SetCurrentPeriod(ctx context.Context, id string) error
	ArchivePeriod(ctx context.Context, id string) error
	UpdatePeriod(ctx context.Context, p *models.Period) error
	DeletePeriod(ctx context.Context, id string) error
	CountObjectivesInPeriod(ctx context.Context, periodID string) (int64, error)
}

// ObjectiveRepository 目标持久化。
type ObjectiveRepository interface {
	CreateObjective(ctx context.Context, o *models.Objective) error
	GetObjective(ctx context.Context, id string) (*models.Objective, error)
	UpdateObjective(ctx context.Context, o *models.Objective) error
	DeleteObjective(ctx context.Context, id string) error
	ListObjectives(ctx context.Context, periodID string) ([]*models.Objective, error)
	ListByParent(ctx context.Context, parentID string) ([]*models.Objective, error)
	ListTopLevel(ctx context.Context, periodID string) ([]*models.Objective, error)
	GetObjectivePeriod(ctx context.Context, id string) (string, error)
	UpdateObjectiveProgress(ctx context.Context, id string, progress float64) error
}

// KeyResultRepository KR持久化。
type KeyResultRepository interface {
	CreateKeyResult(ctx context.Context, kr *models.KeyResult) error
	GetKeyResult(ctx context.Context, id string) (*models.KeyResult, error)
	UpdateKeyResult(ctx context.Context, kr *models.KeyResult) error
	UpdateKRProgress(ctx context.Context, id string, current, progress float64) error
	ListByObjective(ctx context.Context, objectiveID string) ([]*models.KeyResult, error)
	DeleteKeyResult(ctx context.Context, id string) error
}

// KRUpdateRepository KR更新记录持久化。
type KRUpdateRepository interface {
	CreateKRUpdate(ctx context.Context, u *models.KRUpdate) error
	ListByKR(ctx context.Context, krID string, since time.Time) ([]*models.KRUpdate, error)
}

// CommentRepository 评论持久化。
type CommentRepository interface {
	CreateComment(ctx context.Context, c *models.Comment) error
	ListComments(ctx context.Context, targetType models.CommentTarget, targetID string) ([]*models.Comment, error)
}

// LikeRepository 点赞持久化。
type LikeRepository interface {
	CreateLike(ctx context.Context, l *models.Like) error
	DeleteLike(ctx context.Context, targetType, targetID, userID string) error
	ExistsLike(ctx context.Context, targetType, targetID, userID string) (bool, error)
	CountLikes(ctx context.Context, targetType, targetID string) (int64, error)
}

// ReviewRepository 复盘评分持久化。
type ReviewRepository interface {
	UpsertReview(ctx context.Context, r *models.Review) error
	GetReview(ctx context.Context, id string) (*models.Review, error)
	GetByObjective(ctx context.Context, objectiveID string) (*models.Review, error)
	ListByPeriod(ctx context.Context, periodID string) ([]*models.Review, error)
}

// ActivityRepository 动态时间线持久化。
type ActivityRepository interface {
	ListRecent(ctx context.Context, limit int) ([]*models.Activity, error)
}

// AuditRepository 操作日志持久化。
type AuditRepository interface {
	CreateAudit(ctx context.Context, a *models.AuditLog) error
	ListAudit(ctx context.Context, limit int) ([]*models.AuditLog, error)
}

// CustomFieldRepository Objective 自定义字段（自由键值）持久化。org_id 做租户隔离。
type CustomFieldRepository interface {
	// SetFields 整表替换某目标的全部自定义字段（delete+insert）。空 map 清空。
	SetFields(ctx context.Context, objectiveID string, fields map[string]string) error
	// ListFields 返回某目标的自定义字段（field_key→value）。
	ListFields(ctx context.Context, objectiveID string) (map[string]string, error)
	// DeleteFields 删除某目标的全部自定义字段。
	DeleteFields(ctx context.Context, objectiveID string) error
}
