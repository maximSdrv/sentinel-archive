package retention

import (
	"context"

	"github.com/opticoder/ctx-log/go/ctx_log"
	"github.com/robfig/cron/v3"

	"sentinel-archive-api/internal/services/database"
)

var logging = ctx_log.GetLogger(nil)

const (
	retentionSchedule = "0 2 * * *" // 2 AM UTC daily
)

type Service struct {
	svcDb         *database.Service
	retentionDays int
	cron          *cron.Cron
}

func New(svcDb *database.Service, retentionDays int) *Service {
	return &Service{
		svcDb:         svcDb,
		retentionDays: retentionDays,
		cron:          cron.New(),
	}
}

func (s *Service) ScheduleCleanup(ctx context.Context) {
	logging.Debugf("Scheduling retention cleanup with %d days retention period", s.retentionDays)

	go func() {
		if err := s.svcDb.RemoveOutdatedRecords(ctx, s.retentionDays); err != nil {
			logging.Errorf("Initial cleanup failed: %v", err)
		}
	}()

	_, err := s.cron.AddFunc(retentionSchedule, func() {
		if err := s.svcDb.RemoveOutdatedRecords(ctx, s.retentionDays); err != nil {
			logging.Errorf("Scheduled cleanup failed: %v", err)
		}
	})
	if err != nil {
		logging.Errorf("Failed to schedule cleanup job: %v", err)
		return
	}

	s.cron.Start()
	logging.Info("Retention cleanup scheduled for 2 AM UTC daily")
}

func (s *Service) StopScheduler() {
	logging.Debugf("Stopping retention scheduler")
	ctx := s.cron.Stop()
	<-ctx.Done()
	logging.Info("Retention scheduler stopped")
}
