package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"company-okr-system/internal/models"
	"company-okr-system/internal/service"
	"company-okr-system/internal/tenantctx"
)

// ContextKey 上下文键类型，避免键冲突。
type ContextKey string

const (
	CtxUser ContextKey = "user"

	// SessionCookieName 浏览器会话 cookie 名。WebSocket 握手无法自定义请求头，
	// 前端登录后由服务端写入该 cookie，握手时浏览器自动携带，服务端据此鉴权。
	SessionCookieName = "okr_session"
)

// JWTAuth JWT 鉴权中间件。校验 Authorization: Bearer <token>。
func JWTAuth(jwt service.JWTIssuer) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token format"})
			return
		}
		p, err := jwt.Parse(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set(string(CtxUser), &service.Principal{
			UserID: p.UserID, Email: p.Email, Role: models.Role(p.Role), OrgID: p.OrgID,
		})
		// 把租户 org_id 注入请求 context，使下游仓储按 ctx 隔离数据。
		c.Request = c.Request.WithContext(tenantctx.WithOrg(c.Request.Context(), p.OrgID))
		c.Next()
	}
}

// RequireRole 要求指定角色之一才能访问。
func RequireRole(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := currentUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		for _, r := range roles {
			if p.Role == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
	}
}

// currentUser 从 gin.Context 取出当前用户。
func currentUser(c *gin.Context) (*service.Principal, bool) {
	v, ok := c.Get(string(CtxUser))
	if !ok {
		return nil, false
	}
	p, ok := v.(*service.Principal)
	return p, ok
}

// CurrentUser 供 handler 使用的公开访问函数。
func CurrentUser(c *gin.Context) (*service.Principal, bool) {
	return currentUser(c)
}

// ResolveSession 从请求中解析会话身份，供无法走 JWTAuth 中间件的端点（如
// WebSocket 握手）复用。解析顺序：
//  1. okr_session cookie（浏览器握手自动携带）
//  2. Authorization: Bearer <token>（程序化客户端）
//
// 解析失败返回 (nil, false)，调用方应回 401。成功时把 Principal 与租户
// 上下文一并注入 gin.Context，保证后续 Hub 按组织路由。
func ResolveSession(c *gin.Context, jwt service.JWTIssuer) (*service.Principal, bool) {
	token := ""
	if cookie, err := c.Cookie(SessionCookieName); err == nil && cookie != "" {
		token = cookie
	} else if auth := c.GetHeader("Authorization"); auth != "" {
		if parts := strings.SplitN(auth, " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
			token = strings.TrimSpace(parts[1])
		}
	}
	if token == "" {
		return nil, false
	}
	p, err := jwt.Parse(token)
	if err != nil {
		return nil, false
	}
	principal := &service.Principal{
		UserID: p.UserID, Email: p.Email, Role: models.Role(p.Role), OrgID: p.OrgID,
	}
	c.Set(string(CtxUser), principal)
	c.Request = c.Request.WithContext(tenantctx.WithOrg(c.Request.Context(), p.OrgID))
	return principal, true
}

// ContextWithUser 用于把 user 注入 context（供 service 传递）。
func ContextWithUser(ctx context.Context, p *service.Principal) context.Context {
	return context.WithValue(ctx, CtxUser, p)
}
