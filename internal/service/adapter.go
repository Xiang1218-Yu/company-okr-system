package service

import (
	"context"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/authutil"
	"company-okr-system/internal/pkg/idutil"
)

// Principal 是从 JWT 解析出的当前用户身份，供 service/handler 使用。
type Principal struct {
	UserID string
	Email  string
	Role   models.Role
	OrgID  string // 所属组织（租户）
}

// --- 适配器：把 pkg/authutil 适配为 service 端口 ---

// JWTAdapter 适配 authutil.JWTManager。
type JWTAdapter struct {
	mgr *authutil.JWTManager
}

func NewJWTAdapter(mgr *authutil.JWTManager) *JWTAdapter { return &JWTAdapter{mgr: mgr} }

func (a *JWTAdapter) Issue(userID, email, role, orgID string) (string, error) {
	return a.mgr.Issue(userID, email, role, orgID)
}

func (a *JWTAdapter) Parse(tokenStr string) (*Principal, error) {
	c, err := a.mgr.Parse(tokenStr)
	if err != nil {
		return nil, err
	}
	return &Principal{UserID: c.UserID, Email: c.Email, Role: models.Role(c.Role), OrgID: c.OrgID}, nil
}

// PasswordAdapter 适配 authutil 哈希函数。
type PasswordAdapter struct{}

func (PasswordAdapter) Hash(plain string) (string, error)  { return authutil.HashPassword(plain) }
func (PasswordAdapter) Check(plain, hash string) bool     { return authutil.CheckPassword(plain, hash) }

// AuditAdapter 适配 repository.AuditRepository，实现 AuditRecorder。
type AuditAdapter struct {
	repo interface {
		CreateAudit(ctx context.Context, a *models.AuditLog) error
	}
}

func NewAuditAdapter(repo interface {
	CreateAudit(ctx context.Context, a *models.AuditLog) error
}) *AuditAdapter { return &AuditAdapter{repo: repo} }

func (a *AuditAdapter) Record(ctx context.Context, userID, action, resource, resourceID, detail string) {
	_ = a.repo.CreateAudit(ctx, &models.AuditLog{
		ID:         idutil.NewID(),
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Detail:     detail,
		CreatedAt:  time.Now(),
	})
}
