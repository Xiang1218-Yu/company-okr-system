package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"company-okr-system/internal/models"
	"company-okr-system/internal/pkg/idutil"
	"company-okr-system/internal/repository"
	"company-okr-system/internal/tenantctx"
)

var (
	ErrEmailExists       = errors.New("email already registered")
	ErrInvalidCredential = errors.New("invalid email or password")
	ErrPermissionDenied  = errors.New("permission denied")
)

// AuthService 用户注册/登录业务逻辑。
type AuthService struct {
	repo  repository.Repository
	jwt   JWTIssuer
	pwd   PasswordHasher
	audit AuditRecorder
}

func NewAuthService(repo repository.Repository, jwt JWTIssuer, pwd PasswordHasher) *AuthService {
	// audit 通过 repo 在方法内按需调用；为统一端口，这里用 AuditAdapter。
	return &AuthService{repo: repo, jwt: jwt, pwd: pwd, audit: NewAuditAdapter(repo)}
}

type RegisterInput struct {
	Email      string
	Password   string
	Name       string
	Department string
}

// Register 注册新用户。组织归属按邮箱域名匹配 organizations.domain，无匹配则失败。
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*models.User, string, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" || in.Password == "" || in.Name == "" {
		return nil, "", errors.New("email, password and name are required")
	}
	if existing, err := s.repo.GetUserByEmail(ctx, email); err == nil && existing != nil {
		return nil, "", ErrEmailExists
	}
	// 按邮箱域名发现租户。
	domain := emailDomain(email)
	org, err := s.repo.GetOrganizationByDomain(ctx, domain)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, "", ErrOrgNotFound
		}
		return nil, "", err
	}
	hash, err := s.pwd.Hash(in.Password)
	if err != nil {
		return nil, "", err
	}
	u := &models.User{
		ID:           idutil.NewID(),
		Email:        email,
		PasswordHash: hash,
		Name:         in.Name,
		Role:         models.RoleMember,
		OrgID:        org.ID,
		Department:   in.Department,
		CreatedAt:    time.Now(),
	}
	// 注入租户上下文，使 CreateUser 写入 org_id。
	ctx = tenantctx.WithOrg(ctx, org.ID)
	if err := s.repo.CreateUser(ctx, u); err != nil {
		return nil, "", err
	}
	s.audit.Record(ctx, u.ID, "create", "user", u.ID, "register")
	token, err := s.jwt.Issue(u.ID, u.Email, string(u.Role), u.OrgID)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

// Login 校验密码并签发 Token。GetUserByEmail 保持全局（发现租户）。
func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	u, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, "", ErrInvalidCredential
		}
		return nil, "", err
	}
	if !s.pwd.Check(password, u.PasswordHash) {
		return nil, "", ErrInvalidCredential
	}
	token, err := s.jwt.Issue(u.ID, u.Email, string(u.Role), u.OrgID)
	if err != nil {
		return nil, "", err
	}
	s.audit.Record(tenantctx.WithOrg(ctx, u.OrgID), u.ID, "login", "user", u.ID, "login")
	return u, token, nil
}

// emailDomain 取邮箱 @ 后域名（小写）。无 @ 返回空。
func emailDomain(email string) string {
	i := strings.LastIndex(email, "@")
	if i < 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(email[i+1:]))
}

// GetProfile 获取用户资料。
func (s *AuthService) GetProfile(ctx context.Context, userID string) (*models.User, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// CanManageObjective 判断用户是否有权管理某目标（负责人/管理员/部门或团队负责人）。
func (s *AuthService) CanManageObjective(ctx context.Context, userID string, obj *models.Objective) bool {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return false
	}
	if u.Role == models.RoleAdmin {
		return true
	}
	if obj.OwnerID == userID {
		return true
	}
	if u.Role == models.RoleDeptLead || u.Role == models.RoleTeamLead {
		return true
	}
	return false
}
