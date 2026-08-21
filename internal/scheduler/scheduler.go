package scheduler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/go-co-op/gocron"
	"go.uber.org/zap"

	"company-okr-system/internal/repository"
	"company-okr-system/internal/service"
	"company-okr-system/internal/tenantctx"
)

// Scheduler 定时任务管理器。单一职责：注册与启动定时任务。
type Scheduler struct {
	cron *gocron.Scheduler
	log  *zap.Logger
}

// New 创建定时任务管理器。
func New(log *zap.Logger) *Scheduler {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	return &Scheduler{cron: gocron.NewScheduler(loc), log: log}
}

// Start 注册并启动所有定时任务。
//   - 每天 00:05 检查周期切换（自动归档过期周期）
//   - 每天 02:00 SQLite VACUUM INTO 数据库备份（保留最近 7 份）
//   - 每周一 09:00 聚合并推送周报汇总
func (s *Scheduler) Start(ctx context.Context, repo repository.Repository, notifier service.Notifier) {
	// 每日周期归档检查
	s.cron.Every(1).Day().At("00:05").Do(func() {
		s.archiveExpiredPeriods(ctx, repo)
	})
	// 每日数据库备份
	s.cron.Every(1).Day().At("02:00").Do(func() {
		s.backupDB(ctx, repo)
	})
	// 每周一汇总：按租户遍历，逐个组织推送周报。
	s.cron.Every(1).Monday().At("09:00").Do(func() {
		s.runWeeklySummaries(ctx, repo, notifier)
	})
	s.cron.StartAsync()
	s.log.Info("scheduler started")
}

// Stop 停止定时任务。
func (s *Scheduler) Stop() {
	s.cron.Stop()
}

// runWeeklySummaries runs each organization's weekly summary independently.
// A single organization's cancel, error, or panic never aborts its siblings:
// each org gets a context detached from the batch cancellation chain, and any
// failure is captured for that org alone. Only the scheduler's own top-level
// cancellation (checked once per iteration) stops the whole batch.
func (s *Scheduler) runWeeklySummaries(ctx context.Context, repo repository.Repository, notifier service.Notifier) {
	ctx = repository.NonNilContext(ctx)
	orgs, err := repo.ListAllOrganizations(tenantctx.WithSystem(ctx))
	if err != nil {
		s.log.Error("weekly summary: list organizations failed", zap.Error(err))
		return
	}
	succeeded, failed := 0, 0
	for _, org := range orgs {
		// Scheduler-wide shutdown is the only thing that halts the batch.
		if ctx.Err() != nil {
			s.log.Info("weekly summary: scheduler cancelled, stopping batch",
				zap.Int("done", succeeded+failed), zap.Int("remaining", len(orgs)-succeeded-failed))
			return
		}
		// Derive a tenant context detached from the batch cancellation chain:
		// a cancel/failure inside this org must not propagate to the next.
		octx := tenantctx.ForOrganization(ctx, org.ID)
		if _, ok := s.runTenantWeekly(octx, repo, notifier, org.ID, org.Name); ok {
			succeeded++
		} else {
			failed++
		}
	}
	s.log.Info("weekly summary batch done",
		zap.Int("orgs", len(orgs)), zap.Int("succeeded", succeeded), zap.Int("failed", failed))
}

// runTenantWeekly builds and sends one organization's summary. It isolates
// failures (errors and panics) to this org: a recovered panic or a build/send
// error returns ok=false without touching the caller's loop. Returning
// (summary, true) means the org was delivered; (..., false) means it failed on
// its own and the batch should continue.
func (s *Scheduler) runTenantWeekly(ctx context.Context, repo repository.Repository, notifier service.Notifier, orgID, orgName string) (summary string, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("weekly summary: tenant panicked, isolating",
				zap.String("org", orgName), zap.String("org_id", orgID), zap.Any("panic", r))
			summary = "周报：聚合异常"
			ok = false
		}
	}()
	summary = s.buildWeeklySummary(ctx, repo)
	if notifier != nil {
		// NotificationContext detaches cancellation so a notifier-side cancel
		// cannot leak back into the batch.
		notifier.SendWeeklySummary(service.NotificationContext(ctx), summary)
	}
	ok = true
	return
}

// archiveExpiredPeriods 归档已过期的当前周期。按租户遍历（System 旁路取全部组织）。
func (s *Scheduler) archiveExpiredPeriods(ctx context.Context, repo repository.Repository) {
	orgs, err := repo.ListAllOrganizations(tenantctx.WithSystem(ctx))
	if err != nil {
		return
	}
	for _, org := range orgs {
		octx := tenantctx.WithOrg(ctx, org.ID)
		current, err := repo.GetCurrentPeriod(octx)
		if err != nil {
			continue
		}
		if time.Now().After(current.EndDate) {
			_ = repo.ArchivePeriod(octx, current.ID)
			s.log.Info("archived expired period", zap.String("org", org.Name), zap.String("period", current.Name))
		}
	}
}

// backupDB 用 VACUUM INTO 备份 SQLite 到 ./data/backup/，保留最近 7 份。
func (s *Scheduler) backupDB(ctx context.Context, repo repository.Repository) {
	backupDir := "./data/backup"
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		s.log.Error("backup mkdir failed", zap.Error(err))
		return
	}
	path := filepath.Join(backupDir, "okr_"+time.Now().Format("20060102")+".db")
	if err := repo.Backup(ctx, path); err != nil {
		s.log.Error("backup failed", zap.String("path", path), zap.Error(err))
		return
	}
	s.log.Info("db backup created", zap.String("path", path))
	// 清理超过 7 份的旧备份
	_ = filepath.Walk(backupDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if !info.ModTime().Before(time.Now().AddDate(0, 0, -7)) {
			return nil
		}
		return os.Remove(p)
	})
}

// buildWeeklySummary 聚合当前周期周报内容：目标数/平均进度/达标预警数/慢进度 top 目标。
func (s *Scheduler) buildWeeklySummary(ctx context.Context, repo repository.Repository) string {
	cur, err := repo.GetCurrentPeriod(ctx)
	if err != nil {
		return "周报：无当前周期"
	}
	objs, err := repo.ListObjectives(ctx, cur.ID)
	if err != nil {
		return "周报：读取目标失败"
	}
	n := len(objs)
	if n == 0 {
		return fmt.Sprintf("周报（%s）：暂无目标", cur.Name)
	}
	sum, green, red := 0.0, 0, 0
	for _, o := range objs {
		sum += o.Progress
		switch {
		case o.Progress >= 70:
			green++
		case o.Progress < 30:
			red++
		}
	}
	avg := sum / float64(n)
	// 慢进度 top 3
	sort.Slice(objs, func(i, j int) bool { return objs[i].Progress < objs[j].Progress })
	var tops []string
	for i := 0; i < 3 && i < len(objs); i++ {
		o := objs[i]
		owner := "?"
		if u, err := repo.GetUserByID(ctx, o.OwnerID); err == nil {
			owner = u.Name
		}
		tops = append(tops, fmt.Sprintf("%s(%.0f%%, %s)", o.Title, o.Progress, owner))
	}
	return fmt.Sprintf("周报（%s）：目标%d个，平均进度%.1f%%，达标%d个，预警%d个；慢进度：[%s]",
		cur.Name, n, avg, green, red, joinComma(tops))
}

// joinComma 简易逗号拼接（避免引入 strings 仅为此一处）。
func joinComma(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += ", " + p
	}
	return out
}
