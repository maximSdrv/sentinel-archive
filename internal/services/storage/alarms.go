package storage_service

import (
	"context"
	"time"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/services/conversion"
)

const (
	storageBatchSize = 500
)

func (s *Service) SendAlarm(ctx context.Context, alarm *apiv1.Alarm) {
	logger := logging.WithCtxFields(ctx)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf("Panic in alarm insert: %v", r)
			}
		}()

		logger.Debugf("Inserting alarm %s", alarm.GetId())
		if err := s.svcDb.InsertAlarm(context.WithoutCancel(ctx), alarm); err != nil {
			logger.WithError(err).Warn("Failed to insert alarm")
			return
		}
		logger.Debugf("Alarm %s inserted", alarm.GetId())
	}()
}

func (s *Service) forEachAlarm(
	ctx context.Context,
	sourceID string,
	request *apiv1.AlarmsRequest,
	minTime *time.Time,
	fn func(*apiv1.Alarm) error,
) error {
	logger := logging.WithCtxFields(ctx)

	if sourceID != "" {
		logger.Debugf("Querying alarms for source: %s", sourceID)
	} else {
		logger.Debug("Querying alarms for all sources")
	}

	dateMin, dateMax := conversion.BuildDateRange(request)
	if minTime != nil {
		dateMin = *minTime
	}

	className := ""
	if request != nil && request.ClassName != nil {
		className = *request.ClassName
	}

	offset := 0
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		batch, err := s.svcDb.GetAlarmBatch(ctx, sourceID, className, dateMin, dateMax, storageBatchSize, offset)
		if err != nil {
			return err
		}

		for i := range batch {
			alarm := conversion.ModelToAlarm(&batch[i])
			if err := fn(alarm); err != nil {
				return err
			}
		}

		if len(batch) < storageBatchSize {
			break
		}
		offset += storageBatchSize
	}

	return nil
}
