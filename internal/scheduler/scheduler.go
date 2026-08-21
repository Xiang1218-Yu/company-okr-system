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

	"company-okr-system/internal/pkg/okrutil"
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
	return &Scheduler{cron: gocron.NewScheduler(okrutil.BusinessLocation()), log: log}
}

// Start 注册并启动所有定时任务。
//   - 每天 00:05（业务时区）检查周期切换：仅当归档对象已越过其结束日（进入次日）才归档，
//     结束日当天周期仍有效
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
		orgs, err := repo.ListAllOrganizations(tenantctx.WithSystem(ctx))
		if err != nil {
			s.log.Error("weekly summary: list orgs failed", zap.Error(err))
			return
		}
		for _, org := range orgs {
			summary := s.buildWeeklySummary(tenantctx.WithOrg(ctx, org.ID), repo)
			if notifier != nil {
				notifier.SendWeeklySummary(ctx, summary)
				s.log.Info("weekly summary sent", zap.String("org", org.Name), zap.String("summary", summary))
			}
		}
	})
	s.cron.StartAsync()
	s.log.Info("scheduler started")
}

// Stop 停止定时任务。
func (s *Scheduler) Stop() {
	s.cron.Stop()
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
		if periodExpiredAt(time.Now().In(okrutil.BusinessLocation()), current.EndDate) {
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

// periodExpiredAt 判断周期是否已过有效期。end 是周期的结束日（DATE，按业务时区
// 解析为该日零点）。语义：结束日表示业务日的结束时刻，周期在整个结束日当天
// 仍然有效；只有在越过结束日次日的零点之后，才算真正过期，方可归档。
//
// 失效时刻统一由 okrutil.EndOfDay 计算，确保解析、过期判断与调度更新共用同一
// 边界。调用方传入的 now 应位于业务时区，以与 end 的解析时区一致。
func periodExpiredAt(now, end time.Time) bool {
	return !now.Before(okrutil.EndOfDay(end))
}
