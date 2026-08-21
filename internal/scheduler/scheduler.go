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

	"company-okr-system/internal/models"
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

// runWeeklySummaries 逐组织聚合并推送周报。
//
// 失败隔离原则：单个组织的取消/错误只在自身范围内生效，不得截断其他组织。
//   - 父 ctx（进程级）取消时，各组织的派生 ctx 随之取消并尽快退出——这是
//     唯一允许中断整个批次的信号。
//   - 单个组织自身的失败（构建错误、发送失败、panic）被捕获后 continue，
//     不向上传播、不取消父 ctx，因此不影响后续组织。
//   - 每个组织使用独立派生 ctx，避免 buildWeeklySummary 的 DB 查询把组织级
//     取消信号回灌到共享父 ctx。
func (s *Scheduler) runWeeklySummaries(ctx context.Context, repo repository.Repository, notifier service.Notifier) {
	ctx = repository.NonNilContext(ctx)
	orgs, err := repo.ListAllOrganizations(tenantctx.WithSystem(ctx))
	if err != nil {
		s.log.Warn("weekly summary: list organizations failed", zap.Error(err))
		return
	}
	var ok, fail int
	for _, org := range orgs {
		// 进程级取消：唯一允许中断整个批次的信号。
		if ctx.Err() != nil {
			s.log.Info("weekly summary: batch cancelled by parent context", zap.String("org", org.Name))
			return
		}
		// 每组织独立 ctx：派生自父 ctx（继承进程级取消）并附加 org id，
		// 使构建与通知共用同一组织级上下文。组织级失败不取消父 ctx，
		// 从而隔离到自身范围。cancel() 在每条退出路径上显式释放。
		orgCtx, cancel := context.WithCancel(tenantctx.ForOrganization(ctx, org.ID))
		orgErr := s.runOrgWeeklySummary(orgCtx, org, repo, notifier)
		cancel()
		if orgErr != nil {
			fail++
			s.log.Warn("weekly summary: org failed, skipping",
				zap.String("org", org.Name), zap.String("org_id", org.ID), zap.Error(orgErr))
			continue
		}
		ok++
	}
	s.log.Info("weekly summary: batch done",
		zap.Int("total", len(orgs)), zap.Int("ok", ok), zap.Int("failed", fail))
}

// runOrgWeeklySummary 构建并推送单个组织的周报。任何失败（DB 错误、发送
// panic）都转为 error 返回，由调用方隔离，绝不向上传播 panic 或取消父 ctx。
func (s *Scheduler) runOrgWeeklySummary(ctx context.Context, org *models.Organization, repo repository.Repository, notifier service.Notifier) (outErr error) {
	defer func() {
		if r := recover(); r != nil {
			outErr = fmt.Errorf("org weekly summary panic: %v", r)
		}
	}()
	summary, err := s.buildWeeklySummary(ctx, repo)
	if err != nil {
		return fmt.Errorf("build: %w", err)
	}
	if notifier != nil {
		notifier.SendWeeklySummary(service.NotificationContext(ctx), summary)
	}
	return nil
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
// 返回 error 以便调用方隔离失败组织；DB 错误不再被降级文本吞掉。
func (s *Scheduler) buildWeeklySummary(ctx context.Context, repo repository.Repository) (string, error) {
	cur, err := repo.GetCurrentPeriod(ctx)
	if err != nil {
		return "", fmt.Errorf("get current period: %w", err)
	}
	objs, err := repo.ListObjectives(ctx, cur.ID)
	if err != nil {
		return "", fmt.Errorf("list objectives: %w", err)
	}
	n := len(objs)
	if n == 0 {
		return fmt.Sprintf("周报（%s）：暂无目标", cur.Name), nil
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
		cur.Name, n, avg, green, red, joinComma(tops)), nil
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
