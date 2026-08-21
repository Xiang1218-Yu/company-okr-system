package sqlite

import (
	"errors"

	"company-okr-system/internal/repository"
)

// ErrNotFound 复用 repository.ErrNotFound，统一未找到错误。
var ErrNotFound = repository.ErrNotFound

// ErrMissingTenant 写操作缺少租户上下文（ctx 无 org 且非 System），拒绝写孤儿行。
var ErrMissingTenant = errors.New("missing tenant context")

// ErrCrossPeriodParent 复用 repository.ErrCrossPeriodParent，跨周期父子关系统一拒绝。
var ErrCrossPeriodParent = repository.ErrCrossPeriodParent
