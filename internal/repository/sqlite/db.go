package sqlite

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Open 创建并打开 SQLite 数据库，执行建表迁移。
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	// SQLite 写串行，避免并发锁冲突。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// migrate 执行数据库表结构迁移。单一职责：DDL。
func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS organizations (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			domain TEXT,
			created_by TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS teams (
			id TEXT PRIMARY KEY,
			org_id TEXT NOT NULL,
			parent_id TEXT,
			name TEXT NOT NULL,
			type TEXT NOT NULL DEFAULT 'team',
			FOREIGN KEY(org_id) REFERENCES organizations(id)
		);`,
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			name TEXT NOT NULL,
			avatar TEXT,
			role TEXT NOT NULL DEFAULT 'member',
			team_id TEXT,
			department TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(team_id) REFERENCES teams(id)
		);`,
		`CREATE TABLE IF NOT EXISTS periods (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			start_date DATE NOT NULL,
			end_date DATE NOT NULL,
			is_current INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS objectives (
			id TEXT PRIMARY KEY,
			period_id TEXT NOT NULL,
			parent_id TEXT,
			owner_id TEXT NOT NULL,
			team_id TEXT,
			title TEXT NOT NULL,
			description TEXT,
			weight INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			progress REAL NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(period_id) REFERENCES periods(id),
			FOREIGN KEY(owner_id) REFERENCES users(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_objectives_period ON objectives(period_id);`,
		`CREATE INDEX IF NOT EXISTS idx_objectives_parent ON objectives(parent_id);`,
		`CREATE TABLE IF NOT EXISTS key_results (
			id TEXT PRIMARY KEY,
			objective_id TEXT NOT NULL,
			title TEXT NOT NULL,
			initial_value REAL NOT NULL DEFAULT 0,
			current_value REAL NOT NULL DEFAULT 0,
			target_value REAL NOT NULL DEFAULT 0,
			weight INTEGER NOT NULL DEFAULT 1,
			progress REAL NOT NULL DEFAULT 0,
			unit TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(objective_id) REFERENCES objectives(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_kr_objective ON key_results(objective_id);`,
		`CREATE TABLE IF NOT EXISTS kr_updates (
			id TEXT PRIMARY KEY,
			kr_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			value REAL NOT NULL,
			note TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(kr_id) REFERENCES key_results(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_krupdates_kr ON kr_updates(kr_id);`,
		`CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY,
			target_type TEXT NOT NULL,
			target_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			parent_id TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_target ON comments(target_type, target_id);`,
		`CREATE TABLE IF NOT EXISTS likes (
			id TEXT PRIMARY KEY,
			target_type TEXT NOT NULL,
			target_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(target_type, target_id, user_id)
		);`,
		`CREATE TABLE IF NOT EXISTS reviews (
			id TEXT PRIMARY KEY,
			objective_id TEXT NOT NULL,
			self_score INTEGER,
			self_comment TEXT,
			manager_score INTEGER,
			manager_comment TEXT,
			final_score REAL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(objective_id) REFERENCES objectives(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			action TEXT NOT NULL,
			resource TEXT NOT NULL,
			resource_id TEXT,
			detail TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		// 自定义字段：仅挂在 Objective，自由键值；org_id 做租户隔离，objective_id FK 级联删除。
		`CREATE TABLE IF NOT EXISTS objective_custom_fields (
			id TEXT PRIMARY KEY,
			objective_id TEXT NOT NULL,
			org_id TEXT NOT NULL,
			field_key TEXT NOT NULL,
			field_value TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(objective_id) REFERENCES objectives(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_cfield_objective ON objective_custom_fields(objective_id);`,
		`CREATE INDEX IF NOT EXISTS idx_cfield_org ON objective_custom_fields(org_id);`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("migrate statement [%s]: %w", s, err)
		}
	}
	// 已有库补 org_id 列（幂等 ALTER）+ 回填 org_id（幂等）。新库同样安全执行。
	if err := migrateColumns(db); err != nil {
		return fmt.Errorf("migrate columns: %w", err)
	}
	if err := migrateBackfillOrg(db); err != nil {
		return fmt.Errorf("backfill org: %w", err)
	}
	return nil
}

// orgTables 需补 org_id 列的业务表。teams 已有，organizations 无需。
var orgTables = []string{
	"users", "periods", "objectives", "key_results", "kr_updates",
	"comments", "likes", "reviews", "audit_logs",
}

// migrateColumns 用 PRAGMA table_info 探测，缺 org_id 则 ALTER ADD COLUMN（可空，
// SQLite 无法 ALTER 加 NOT NULL/FK），并补各表 org_id 索引。幂等。
func migrateColumns(db *sql.DB) error {
	for _, t := range orgTables {
		if err := addColumnIfMissing(db, t, "org_id", "TEXT"); err != nil {
			return fmt.Errorf("table %s: %w", t, err)
		}
	}
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_users_org ON users(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_periods_org ON periods(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_objectives_org ON objectives(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_key_results_org ON key_results(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_kr_updates_org ON kr_updates(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_comments_org ON comments(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_likes_org ON likes(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_reviews_org ON reviews(org_id);`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_org ON audit_logs(org_id);`,
	}
	for _, s := range indexes {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("index [%s]: %w", s, err)
		}
	}
	return nil
}

// addColumnIfMissing 用 PRAGMA table_info 探测列是否已存在，缺则 ALTER ADD COLUMN。
func addColumnIfMissing(db *sql.DB, table, col, typ string) error {
	rows, err := db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == col {
			return nil // 已存在
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, col, typ))
	return err
}

// migrateBackfillOrg 按既有关系回填 org_id（仅 WHERE org_id IS NULL），保留种子数据。幂等。
// COALESCE 回退到「最早组织」仅在单租户种子期命中；多租户后每行由真实关系派生。
func migrateBackfillOrg(db *sql.DB) error {
	oldestOrg := `(SELECT id FROM organizations ORDER BY created_at LIMIT 1)`
	stmts := []string{
		// users: team→org，否则回退最早组织
		fmt.Sprintf(`UPDATE users SET org_id = COALESCE(
			(SELECT t.org_id FROM teams t WHERE t.id = users.team_id), %s)
			WHERE org_id IS NULL;`, oldestOrg),
		// periods: 无关系可派生，回退最早组织
		fmt.Sprintf(`UPDATE periods SET org_id = %s WHERE org_id IS NULL;`, oldestOrg),
		// objectives: owner→team→org，否则回退
		fmt.Sprintf(`UPDATE objectives SET org_id = COALESCE(
			(SELECT t.org_id FROM users u JOIN teams t ON t.id = u.team_id WHERE u.id = objectives.owner_id), %s)
			WHERE org_id IS NULL;`, oldestOrg),
		// key_results → objective
		`UPDATE key_results SET org_id = (SELECT o.org_id FROM objectives o WHERE o.id = key_results.objective_id)
			WHERE org_id IS NULL;`,
		// kr_updates → kr → objective
		`UPDATE kr_updates SET org_id = (SELECT o.org_id FROM key_results kr JOIN objectives o ON o.id = kr.objective_id
			WHERE kr.id = kr_updates.kr_id) WHERE org_id IS NULL;`,
		// comments: target_type 多态
		fmt.Sprintf(`UPDATE comments SET org_id = CASE target_type
			WHEN 'objective' THEN (SELECT org_id FROM objectives WHERE id = comments.target_id)
			WHEN 'kr' THEN (SELECT o.org_id FROM key_results kr JOIN objectives o ON o.id = kr.objective_id WHERE kr.id = comments.target_id)
			ELSE %s END
			WHERE org_id IS NULL;`, oldestOrg),
		// likes: 同 comments 形状
		fmt.Sprintf(`UPDATE likes SET org_id = CASE target_type
			WHEN 'objective' THEN (SELECT org_id FROM objectives WHERE id = likes.target_id)
			WHEN 'kr' THEN (SELECT o.org_id FROM key_results kr JOIN objectives o ON o.id = kr.objective_id WHERE kr.id = likes.target_id)
			ELSE %s END
			WHERE org_id IS NULL;`, oldestOrg),
		// reviews → objective
		`UPDATE reviews SET org_id = (SELECT org_id FROM objectives WHERE id = reviews.objective_id)
			WHERE org_id IS NULL;`,
		// audit_logs → user，否则回退
		fmt.Sprintf(`UPDATE audit_logs SET org_id = COALESCE(
			(SELECT org_id FROM users WHERE id = audit_logs.user_id), %s)
			WHERE org_id IS NULL;`, oldestOrg),
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("backfill [%s]: %w", s, err)
		}
	}
	return nil
}
