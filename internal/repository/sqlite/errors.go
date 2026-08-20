package sqlite

import (
	"errors"

	"company-okr-system/internal/repository"
)

// ErrNotFound 复用 repository.ErrNotFound，统一未找到错误。
var ErrNotFound = repository.ErrNotFound

// ErrMissingTenant 写操作缺少租户上下文（ctx 无 org 且非 System），拒绝写孤儿行。
var ErrMissingTenant = errors.New("missing tenant context")

// ErrTenantMismatch 表示写入对象的 org_id 与请求租户不一致。
var ErrTenantMismatch = errors.New("tenant mismatch")
