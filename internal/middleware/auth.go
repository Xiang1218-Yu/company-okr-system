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
)

// JWTAuth JWT 鉴权中间件。校验 Authorization: Bearer <token>。
func JWTAuth(jwt service.JWTIssuer) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if auth := c.GetHeader("Authorization"); auth != "" {
			parts := strings.SplitN(auth, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token format"})
				return
			}
			token = parts[1]
		} else if cookie, err := c.Request.Cookie("okr_session"); err == nil {
			token = cookie.Value
		}
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		p, err := jwt.Parse(token)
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

// ContextWithUser 用于把 user 注入 context（供 service 传递）。
func ContextWithUser(ctx context.Context, p *service.Principal) context.Context {
	return context.WithValue(ctx, CtxUser, p)
}
