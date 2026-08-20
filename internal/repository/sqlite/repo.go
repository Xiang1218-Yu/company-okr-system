package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"company-okr-system/internal/repository"
	"company-okr-system/internal/tenantctx"
)

// base 提供共享的查询能力。repo 与 txRepo 都嵌入 base，只需各自实现 q()。
type base struct {
	qFn func() querier
}

func (b base) q() querier { return b.qFn() }

// repo SQLite 实现，聚合所有子仓库方法（通过嵌入 base）。
type repo struct {
	base
	db *sql.DB
}

// New 构造 SQLite Repository。
func New(db *sql.DB) repository.Repository {
	r := &repo{db: db}
	r.qFn = func() querier { return db }
	return r
}

func (r *repo) Close() error { return r.db.Close() }

// Backup 用 VACUUM INTO 导出一份一致性副本到 path（WAL 模式下也安全）。仅 *sql.DB 支持写连接。
func (r *repo) Backup(ctx context.Context, path string) error {
	// VACUUM INTO 不支持参数绑定，但 path 由内部生成（按日期），不接受外部输入。
	_, err := r.db.ExecContext(ctx, `VACUUM INTO '`+path+`'`)
	return err
}

// WithinTx 在事务中执行 fn。
func (r *repo) WithinTx(ctx context.Context, fn func(repository.Repository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	t := &txRepo{tx: tx}
	t.qFn = func() querier { return tx }
	if err := fn(t); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// txRepo 事务化 Repository。
type txRepo struct {
	base
	tx *sql.Tx
}

func (t *txRepo) Close() error { return nil }

// Backup 不能在事务内执行（VACUUM 不允许在事务中运行），txRepo 委派失败。
func (t *txRepo) Backup(ctx context.Context, path string) error {
	return errors.New("backup not supported within a transaction")
}

func (t *txRepo) WithinTx(ctx context.Context, fn func(repository.Repository) error) error {
	return fn(t) // 嵌套复用当前事务
}

// orgClause 解析 ctx 的租户过滤条件。
//   - System 旁路（调度器/种子器）：("", "", true)，查询不加过滤、不绑 org。
//   - 有 org：(" AND org_id = ?", orgID, true)，绑 ctx org。
//   - 都没有：("", "", false)，调用方 SELECT 返回空集（fail-closed）、INSERT 报错。
func orgClause(ctx context.Context) (clause, bind string, ok bool) {
	if tenantctx.IsSystem(ctx) {
		return "", "", true
	}
	if org, has := tenantctx.OrgFrom(ctx); has {
		return " AND org_id = ?", org, true
	}
	return "", "", false
}

// orgFromCtx 取 ctx 的 org_id；缺省返回空串（fail-closed 由调用方处理）。
func orgFromCtx(ctx context.Context) string {
	org, _ := tenantctx.OrgFrom(ctx)
	return org
}
