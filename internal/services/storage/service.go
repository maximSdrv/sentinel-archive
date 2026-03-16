package storage_service

import (
	"context"
	"time"

	"github.com/opticoder/ctx-log/go/ctx_log"

	"sentinel-archive-api/internal/db/models"
	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

var logging = ctx_log.GetLogger(nil)

type SvcDb interface {
	InsertAlarm(ctx context.Context, alarm *apiv1.Alarm) error
	GetAlarmBatch(ctx context.Context, sourceID, className string, minTime, maxTime time.Time, limit, offset int) ([]models.Alarm, error)
}

type Service struct {
	svcDb SvcDb
}

func New(svcDb SvcDb) *Service {
	return &Service{svcDb: svcDb}
}
