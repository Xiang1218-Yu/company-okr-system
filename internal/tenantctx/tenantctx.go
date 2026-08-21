package tenantctx

import "context"

// tenantctx 把当前请求的租户 org_id 与 System 旁路以 context.Value 贯穿
// handler→service→repository→WithinTx，避免改仓储接口签名。
//
// 语义：
//   - WithOrg：普通请求路径，org_id 来自 JWT。
//   - WithSystem：后台/引导路径（调度器、种子器空探针、迁移回填校验），
//     仓储查询不加 org 过滤、可跨租户读。
//   - 两者皆无：SELECT 返回空集（fail-closed，不泄露）；INSERT 由调用方显式注入。

type orgKey struct{}
type systemKey struct{}

// WithOrg 返回携带 orgID 为活动租户的 ctx。
func WithOrg(ctx context.Context, orgID string) context.Context {
	return context.WithValue(ctx, orgKey{}, orgID)
}

// ForOrganization derives a tenant context for a single organization from a
// batch/scheduler context. The derived context carries the orgID and the
// parent's values but is detached from the parent's cancellation chain, so a
// cancel/failure inside one organization cannot short-circuit its siblings in
// the same batch. Only the scheduler's own top-level cancellation stops the
// whole batch — each tenant observes that via a fresh check, never through a
// shared cancellation channel.
func ForOrganization(ctx context.Context, orgID string) context.Context {
	if ctx == nil {
		return WithOrg(context.Background(), orgID)
	}
	return WithOrg(context.WithoutCancel(ctx), orgID)
}

// WithSystem 返回旁路租户过滤的 ctx（系统/后台）。
func WithSystem(ctx context.Context) context.Context {
	return context.WithValue(ctx, systemKey{}, true)
}

// OrgFrom 返回租户 orgID 与是否存在租户上下文。
func OrgFrom(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(orgKey{}).(string)
	return v, ok && v != ""
}

// IsSystem 报告 ctx 是否处于系统旁路模式。
func IsSystem(ctx context.Context) bool {
	v, ok := ctx.Value(systemKey{}).(bool)
	return ok && v
}
