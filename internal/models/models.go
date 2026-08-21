package models

import "time"

// Role 角色枚举：普通成员/团队负责人/部门负责人/管理员
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleDeptLead Role = "dept_manager"
	RoleTeamLead Role = "team_manager"
	RoleMember   Role = "member"
)

// User 用户表。对应 users。
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Avatar       string    `json:"avatar"`
	Role         Role      `json:"role"`
	OrgID        string    `json:"org_id,omitempty"` // 所属组织（租户）
	TeamID       *string   `json:"team_id,omitempty"`
	Department   string    `json:"department"`
	CreatedAt    time.Time `json:"created_at"`
}

// Organization 组织表。对应 organizations。
type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// Team 团队表（公司 → 部门 → 团队）。
type Team struct {
	ID       string  `json:"id"`
	OrgID    string  `json:"org_id"`
	ParentID *string `json:"parent_id,omitempty"` // 父团队/部门；nil 表示顶级
	Name     string  `json:"name"`
	Type     string  `json:"type"` // company / department / team
}

// Period 周期表。对应 periods。
type Period struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	IsCurrent bool      `json:"is_current"`
	Status    string    `json:"status"` // active / archived
	CreatedAt time.Time `json:"created_at"`
}

// Objective 目标表。对应 objectives。
type Objective struct {
	// ParentID participates in the in-memory alignment graph.
	ID          string    `json:"id"`
	PeriodID    string    `json:"period_id"`
	ParentID    *string   `json:"parent_id,omitempty"` // 上级目标；nil 表示顶级
	OwnerID     string    `json:"owner_id"`
	TeamID      *string   `json:"team_id,omitempty"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Weight      int       `json:"weight"`
	Status      string    `json:"status"` // active / completed / dropped
	Progress    float64   `json:"progress"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// HasParent reports whether an objective participates in the alignment graph.
func (o *Objective) HasParent() bool {
	return o != nil && o.ParentID != nil && *o.ParentID != ""
}

// KeyResult 关键结果表。对应 key_results。
type KeyResult struct {
	ID           string    `json:"id"`
	ObjectiveID  string    `json:"objective_id"`
	Title        string    `json:"title"`
	InitialValue float64   `json:"initial_value"`
	CurrentValue float64   `json:"current_value"`
	TargetValue  float64   `json:"target_value"`
	Weight       int       `json:"weight"`
	Progress     float64   `json:"progress"`
	Unit         string    `json:"unit"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// KRUpdate KR更新记录。对应 kr_updates。
type KRUpdate struct {
	ID        string    `json:"id"`
	KRID      string    `json:"kr_id"`
	UserID    string    `json:"user_id"`
	Value     float64   `json:"value"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentTarget 评论目标类型
type CommentTarget string

const (
	CommentTargetObjective CommentTarget = "objective"
	CommentTargetKR        CommentTarget = "kr"
)

// Comment 评论表。对应 comments。
type Comment struct {
	ID         string        `json:"id"`
	TargetType CommentTarget `json:"target_type"`
	TargetID   string        `json:"target_id"`
	UserID     string        `json:"user_id"`
	Content    string        `json:"content"`
	ParentID   *string       `json:"parent_id,omitempty"`
	CreatedAt  time.Time     `json:"created_at"`
}

// Like 点赞记录（KR进度点赞）。
type Like struct {
	ID         string    `json:"id"`
	TargetType string    `json:"target_type"` // 固定 kr
	TargetID   string    `json:"target_id"`
	UserID     string    `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// Review 复盘评分表。对应 reviews。
type Review struct {
	ID             string    `json:"id"`
	ObjectiveID    string    `json:"objective_id"`
	SelfScore      *int      `json:"self_score,omitempty"`
	SelfComment    string    `json:"self_comment"`
	ManagerScore   *int      `json:"manager_score,omitempty"`
	ManagerComment string    `json:"manager_comment"`
	FinalScore     *float64  `json:"final_score,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Activity 动态时间线（进度更新/评论/点赞聚合的统一动态）。
type Activity struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // kr_update / comment / like
	UserID    string    `json:"user_id"`
	ActorName string    `json:"actor_name"`
	Summary   string    `json:"summary"`
	RefID     string    `json:"ref_id"`
	CreatedAt time.Time `json:"created_at"`
}

// AuditLog 操作日志（创建/更新/删除）。
type AuditLog struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Action     string    `json:"action"` // create / update / delete
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resource_id"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
}
